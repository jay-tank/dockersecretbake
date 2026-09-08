import Fastify from 'fastify';

const fastify = Fastify();

fastify.post('/users', function (request, reply) {
  reply.send({ ok: true });
});
