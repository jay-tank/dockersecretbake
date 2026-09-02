FROM alpine:3.20

ENV DB_PASSWORD=hunter2fakevalue
ENV APP_NAME=myapp

# A later instruction "removing" it does not remove it from layer history.
RUN unset DB_PASSWORD

CMD ["/bin/sh"]
