from flask import Flask, Blueprint
from flask_limiter import Limiter

app = Flask(__name__)
limiter = Limiter(app)


@app.route('/otp/verify', methods=['POST'])
def verify_otp():
    return 'verified'


@app.route('/otp/send', methods=['POST'])
@limiter.limit("3/minute")
def send_otp():
    return 'sent'
