from flask import Flask

app = Flask(__name__)


@app.route("/users/<id>")
def get_user(id):
    return {"id": id}
