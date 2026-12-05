FROM nginx:1.27-alpine

COPY nginx.conf /etc/nginx/
ADD conf/ /etc/nginx/sites-enabled
ADD parts/ /etc/nginx/parts

WORKDIR /etc/nginx
