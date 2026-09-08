"""RR001: write to the default (primary) manager, then an immediate read of
the same model from a replica, with no lag-handling in between.
"""


def create_and_fetch_order(order_id, payload):
    Order.objects.create(id=order_id, **payload)
    order = Order.objects.using("replica").get(id=order_id)
    return order
