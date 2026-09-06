"""Clean: a write and a replica read both occur in the same function, but on
genuinely different models -- this must never be flagged.
"""


def create_order_and_list_products(order_id, payload):
    Order.objects.create(id=order_id, **payload)
    products = Product.objects.using("replica").filter(active=True)
    return list(products)
