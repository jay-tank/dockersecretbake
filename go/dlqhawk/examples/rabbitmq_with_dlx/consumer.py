import pika

connection = pika.BlockingConnection(pika.ConnectionParameters("localhost"))
channel = connection.channel()

channel.queue_declare(
    queue='orders',
    durable=True,
    arguments={'x-dead-letter-exchange': 'orders-dlx'},
)


def callback(ch, method, properties, body):
    process(body)


channel.basic_consume(queue='orders', on_message_callback=callback)
channel.start_consuming()
