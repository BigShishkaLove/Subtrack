FROM nginx:1.27-alpine

COPY nginx.conf /etc/nginx/
COPY conf/ /etc/nginx/templates/
COPY parts/ /etc/nginx/parts

WORKDIR /etc/nginx
