FROM node:24-alpine@sha256:deb5d6677935319519001805859a80efb24b45a7e9e291f574809f3b938eba6f
RUN npm install --ignore-scripts --prefix /opt/mcp @modelcontextprotocol/server-filesystem@2.4.1 @modelcontextprotocol/server-memory@2.2.2 \
    && mkdir /evidence && chown node:node /evidence
COPY fixture.js /opt/fixture.js
USER node
WORKDIR /tmp
