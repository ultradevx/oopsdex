// Oopsdex example: An Express redirect goes to an address from the request (Fastify)
//
// Open this file in VS Code with the Oopsdex extension. The redirect line
// below is underlined. Move the mouse over it to read why:
// a link to your site can send the visitor on to a copy made by an attacker.

const fastify = require('fastify')();

fastify.get('/login/done', async (request, reply) => {
  return reply.redirect(request.query.next);
});

fastify.listen({ port: 3000 });
