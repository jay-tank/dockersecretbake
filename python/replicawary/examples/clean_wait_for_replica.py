"""Clean: same write-then-replica-read shape, but a wait_for_replica() call
sits between the write and the read, disclosing that the lag was
deliberately handled.
"""


def create_and_fetch_order(order_id, payload):
    Order.objects.create(id=order_id, **payload)
    wait_for_replica()
    order = Order.objects.using("replica").get(id=order_id)
    return order


def update_and_fetch_profile(user_id, data):
    """Clean variant: the read is explicitly re-routed to the primary
    instead of the replica, so this is not actually a primary-then-replica
    pattern at all.
    """
    UserProfile.objects.filter(id=user_id).update(**data)
    profile = UserProfile.objects.using("default").get(id=user_id)
    return profile
