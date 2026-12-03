FROM ghcr.io/kukymbr/goose-docker:3.24.1
COPY backend/db/migrations /app/db/migrations
ENTRYPOINT ["goose","-dir","/app/db/migrations"]
CMD ["up"]