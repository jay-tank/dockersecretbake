from flask import Flask

app = Flask(__name__)


@app.route("/users/<id>")
def get_user(id):
    with tracer.start_as_current_span("get_user"):
        return {"id": id}
