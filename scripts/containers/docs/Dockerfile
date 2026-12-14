# The docs server: ./docs is mounted read-only, and Docsify and Mermaid are baked in, so serving needs no network.
FROM nginx:alpine
ARG DOCSIFY_VERSION=4.13.1
ARG MERMAID_VERSION=11.4.1

RUN mkdir -m 755 /vendor
ADD --chmod=644 https://cdn.jsdelivr.net/npm/docsify@${DOCSIFY_VERSION}/lib/docsify.min.js \
	https://cdn.jsdelivr.net/npm/docsify@${DOCSIFY_VERSION}/lib/themes/vue.css \
	https://cdn.jsdelivr.net/npm/docsify@${DOCSIFY_VERSION}/lib/plugins/search.min.js \
	https://cdn.jsdelivr.net/npm/mermaid@${MERMAID_VERSION}/dist/mermaid.min.js \
	/vendor/
COPY nginx.conf /etc/nginx/conf.d/default.conf
