"""A realistic Flask view with no span creation. Run:

    otelspangap check examples/uninstrumented_view.py
"""
from flask import Flask, jsonify

app = Flask(__name__)


@app.route("/orders/<order_id>")
def get_order(order_id):
    order = lookup_order(order_id)
    return jsonify(order)


def lookup_order(order_id):
    return {"id": order_id, "status": "shipped"}
