from confluent_kafka import Consumer, Producer

c = Consumer({
    'bootstrap.servers': 'localhost:9092',
    'group.id': 'orders-group',
    'auto.offset.reset': 'earliest',
})
c.subscribe(['orders'])

producer = Producer({'bootstrap.servers': 'localhost:9092'})

while True:
    msg = c.poll(1.0)
    if msg is None:
        continue
    try:
        process(msg.value())
    except Exception as e:
        producer.produce('orders-dlq', msg.value())
        print("sent to dead-letter topic", e)
    c.commit()
