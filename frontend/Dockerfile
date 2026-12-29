FROM node:26.15.1-bookworm-slim
WORKDIR /app
RUN chown node:node /app
USER node
ENV NUXT_TELEMETRY_DISABLED=1

COPY --chown=node:node package.json package-lock.json ./
RUN --mount=type=cache,target=/home/node/.npm,uid=1000,gid=1000 npm ci --no-audit --no-fund --ignore-scripts
COPY --chown=node:node . .

EXPOSE 3000
CMD ["npm", "run", "dev", "--", "--host", "0.0.0.0"]
