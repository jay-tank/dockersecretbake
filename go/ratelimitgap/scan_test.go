package main

import (
	"os"
	"path/filepath"
	"testing"
)

func writeFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatalf("writing %s: %v", p, err)
	}
	return p
}

func TestScanExpressFindsUnprotectedLogin(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "app.js", `
const express = require('express');
const app = express();
app.post('/login', (req, res) => {
  res.send('ok');
});
`)
	routes, err := ScanDir(dir)
	if err != nil {
		t.Fatalf("ScanDir: %v", err)
	}
	if len(routes) != 1 {
		t.Fatalf("got %d routes, want 1: %+v", len(routes), routes)
	}
	r := routes[0]
	if r.Path != "/login" || r.Category != CategoryLogin || r.RateLimited {
		t.Errorf("got %+v", r)
	}
}

func TestScanExpressInlineLimiterMarksRateLimited(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "app.js", `
const rateLimit = require('express-rate-limit');
const loginLimiter = rateLimit({ windowMs: 900000, max: 5 });
app.post('/login', loginLimiter, (req, res) => {
  res.send('ok');
});
`)
	routes, err := ScanDir(dir)
	if err != nil {
		t.Fatalf("ScanDir: %v", err)
	}
	if len(routes) != 1 {
		t.Fatalf("got %d routes, want 1", len(routes))
	}
	if !routes[0].RateLimited {
		t.Errorf("expected route to be marked rate limited: %+v", routes[0])
	}
}

func TestScanExpressAppUseMountMarksRateLimited(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "app.js", `
const rateLimit = require('express-rate-limit');
const authLimiter = rateLimit({ windowMs: 900000, max: 5 });
app.use('/auth', authLimiter);
app.post('/auth/login', (req, res) => {
  res.send('ok');
});
`)
	routes, err := ScanDir(dir)
	if err != nil {
		t.Fatalf("ScanDir: %v", err)
	}
	if len(routes) != 1 {
		t.Fatalf("got %d routes, want 1", len(routes))
	}
	if !routes[0].RateLimited {
		t.Errorf("expected route mounted under app.use prefix to be rate limited: %+v", routes[0])
	}
}

func TestScanFlaskDecoratorBelowRouteMarksRateLimited(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "views.py", `
from flask import Flask
from flask_limiter import Limiter

app = Flask(__name__)
limiter = Limiter(app)


@app.route('/login', methods=['POST'])
@limiter.limit("5/minute")
def login():
    return 'ok'
`)
	routes, err := ScanDir(dir)
	if err != nil {
		t.Fatalf("ScanDir: %v", err)
	}
	if len(routes) != 1 {
		t.Fatalf("got %d routes, want 1: %+v", len(routes), routes)
	}
	if !routes[0].RateLimited {
		t.Errorf("expected login route to be rate limited: %+v", routes[0])
	}
}

func TestScanFlaskUnprotectedRoute(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "views.py", `
from flask import Flask

app = Flask(__name__)


@app.route('/password-reset', methods=['POST'])
def reset():
    return 'ok'
`)
	routes, err := ScanDir(dir)
	if err != nil {
		t.Fatalf("ScanDir: %v", err)
	}
	if len(routes) != 1 {
		t.Fatalf("got %d routes, want 1", len(routes))
	}
	if routes[0].RateLimited {
		t.Errorf("expected route to NOT be rate limited: %+v", routes[0])
	}
	if routes[0].Category != CategoryPasswordReset {
		t.Errorf("got category %q, want password-reset", routes[0].Category)
	}
}

func TestScanDjangoUrlsFindsSensitiveRoutes(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "urls.py", `
from django.urls import path
from . import views

urlpatterns = [
    path('login/', views.login_view),
]
`)
	routes, err := ScanDir(dir)
	if err != nil {
		t.Fatalf("ScanDir: %v", err)
	}
	if len(routes) != 1 {
		t.Fatalf("got %d routes, want 1: %+v", len(routes), routes)
	}
	if routes[0].Confidence != ConfidenceLow {
		t.Errorf("expected Django routes to be low confidence, got %q", routes[0].Confidence)
	}
}

func TestScanRailsRoutesFindsSensitiveRoutes(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "routes.rb", `
Rails.application.routes.draw do
  post '/login', to: 'sessions#create'
end
`)
	routes, err := ScanDir(dir)
	if err != nil {
		t.Fatalf("ScanDir: %v", err)
	}
	if len(routes) != 1 {
		t.Fatalf("got %d routes, want 1: %+v", len(routes), routes)
	}
	if routes[0].Confidence != ConfidenceLow {
		t.Errorf("expected Rails routes to be low confidence, got %q", routes[0].Confidence)
	}
}

func TestScanIgnoresNonSensitiveRoutes(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "app.js", `
app.get('/health', (req, res) => res.send('ok'));
app.get('/dashboard', (req, res) => res.send('ok'));
`)
	routes, err := ScanDir(dir)
	if err != nil {
		t.Fatalf("ScanDir: %v", err)
	}
	if len(routes) != 0 {
		t.Fatalf("got %d routes, want 0: %+v", len(routes), routes)
	}
}
