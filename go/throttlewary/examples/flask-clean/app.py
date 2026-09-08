from flask import Flask
from flask_limiter import Limiter
from flask_limiter.util import get_remote_address

app = Flask(__name__)
limiter = Limiter(app, key_func=get_remote_address)


# Flask-Limiter's @limiter.limit decorator is applied: clean.
@app.route('/login', methods=['POST'])
@limiter.limit("5 per minute")
def login():
    return 'logged in'
