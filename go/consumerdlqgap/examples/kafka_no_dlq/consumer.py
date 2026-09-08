from confluent_kafka import Consumer

c = Consumer({
    'bootstrap.servers': 'localhost:9092',
    'group.id': 'orders-group',
    'auto.offset.reset': 'earliest',
})
c.subscribe(['orders'])

while True:
    msg = c.poll(1.0)
    if msg is None:
        continue
    try:
        process(msg.value())
    except Exception as e:
        print("failed to process message", e)
    c.commit()
