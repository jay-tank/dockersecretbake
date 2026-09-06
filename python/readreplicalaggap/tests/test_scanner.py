from readreplicalaggap.scanner import scan_source


def codes(source: str) -> list[str]:
    return [f.code for f in scan_source(source)]


def test_django_write_then_replica_read_same_model_is_rr001():
    src = """
def f(order_id, payload):
    Order.objects.create(id=order_id, **payload)
    order = Order.objects.using("replica").get(id=order_id)
    return order
"""
    assert codes(src) == ["RR001"]


def test_django_save_then_replica_read_is_rr001():
    src = """
def f(order_id, payload):
    Order.objects.filter(id=order_id).update(**payload)
    order = Order.objects.using("replica").get(id=order_id)
    return order
"""
    assert codes(src) == ["RR001"]


def test_wait_for_replica_between_write_and_read_is_safe():
    src = """
def f(order_id, payload):
    Order.objects.create(id=order_id, **payload)
    wait_for_replica()
    order = Order.objects.using("replica").get(id=order_id)
    return order
"""
    assert codes(src) == []


def test_sleep_between_write_and_read_is_safe():
    src = """
import time

def f(order_id, payload):
    Order.objects.create(id=order_id, **payload)
    time.sleep(0.1)
    order = Order.objects.using("replica").get(id=order_id)
    return order
"""
    assert codes(src) == []


def test_read_explicitly_rerouted_to_primary_is_safe():
    src = """
def f(user_id, data):
    UserProfile.objects.filter(id=user_id).update(**data)
    profile = UserProfile.objects.using("default").get(id=user_id)
    return profile
"""
    assert codes(src) == []


def test_read_with_no_using_qualifier_is_safe():
    src = """
def f(user_id, data):
    UserProfile.objects.filter(id=user_id).update(**data)
    profile = UserProfile.objects.get(id=user_id)
    return profile
"""
    assert codes(src) == []


def test_write_and_read_on_different_models_is_safe():
    src = """
def f(order_id, payload):
    Order.objects.create(id=order_id, **payload)
    products = Product.objects.using("replica").filter(active=True)
    return list(products)
"""
    assert codes(src) == []


def test_named_primary_replica_connections_literal_sql_is_rr001():
    src = """
def f(primary_db, replica_db, user_id):
    primary_db.execute("UPDATE users SET status = 'active' WHERE id = %s", user_id)
    row = replica_db.execute("SELECT * FROM users WHERE id = %s", user_id)
    return row
"""
    assert codes(src) == ["RR001"]


def test_named_connections_nonliteral_query_is_rr002():
    src = """
def f(primary_db, replica_db, user_id, query):
    primary_db.execute("UPDATE users SET status = 'active' WHERE id = %s", user_id)
    row = replica_db.execute(query, user_id)
    return row
"""
    assert codes(src) == ["RR002"]


def test_write_conn_and_read_conn_naming_is_rr001():
    src = """
def f(write_conn, read_conn, user_id):
    write_conn.execute("INSERT INTO orders (id) VALUES (%s)", user_id)
    row = read_conn.execute("SELECT * FROM orders WHERE id = %s", user_id)
    return row
"""
    assert codes(src) == ["RR001"]


def test_read_beyond_proximity_window_is_safe():
    src = """
def f(order_id, payload):
    Order.objects.create(id=order_id, **payload)
    a = 1
    b = 2
    c = 3
    d = 4
    e = 5
    f_ = 6
    order = Order.objects.using("replica").get(id=order_id)
    return order
"""
    assert codes(src) == []


def test_replica_read_before_write_is_safe():
    src = """
def f(order_id, payload):
    order = Order.objects.using("replica").get(id=order_id)
    Order.objects.create(id=order_id, **payload)
    return order
"""
    assert codes(src) == []


def test_functions_scoped_independently():
    src = """
def bad(order_id, payload):
    Order.objects.create(id=order_id, **payload)
    order = Order.objects.using("replica").get(id=order_id)
    return order

def good(order_id, payload):
    Order.objects.create(id=order_id, **payload)
    wait_for_replica()
    order = Order.objects.using("replica").get(id=order_id)
    return order
"""
    assert codes(src) == ["RR001"]


def test_write_inside_if_read_inside_else_still_linearized():
    src = """
def f(order_id, payload, flag):
    if flag:
        Order.objects.create(id=order_id, **payload)
    else:
        order = Order.objects.using("replica").get(id=order_id)
        return order
"""
    # Documented trade-off: both branches are linearized by proximity, so
    # this disclosed false positive is intentionally still flagged.
    assert codes(src) == ["RR001"]


def test_non_sql_unrelated_calls_are_ignored():
    src = """
def f():
    logger.info("hello")
    cache.get("key")
"""
    assert codes(src) == []
