from flask import Flask

app = Flask(__name__)


# No @limiter.limit decorator anywhere on this route: a genuine RL001.
@app.route('/login', methods=['POST'])
def login():
    return 'logged in'
