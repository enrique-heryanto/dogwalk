# Local Stripe fake (Vercel Labs `emulate`), same as
#   npx emulate --service stripe --port 4000 --seed ...
FROM node:24.18.0-alpine

RUN npm install -g emulate@0.13.0

COPY emulate.config.yaml /config/emulate.config.yaml

EXPOSE 4000
# --host 0.0.0.0: reachable from other containers / the host.
# --base-url: checkout_url must be what the *browser* can open, while the
#   backend talks to this container as http://stripe:4000.
# --port explicitly, since emulate otherwise honors a PORT variable.
CMD ["emulate", "--service", "stripe", "--host", "0.0.0.0", "--port", "4000", \
     "--base-url", "http://localhost:4000", "--seed", "/config/emulate.config.yaml"]
