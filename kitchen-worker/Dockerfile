FROM maven:3.9-eclipse-temurin-21-alpine AS builder
WORKDIR /build
COPY pom.xml .
COPY src ./src
RUN mvn -B package -DskipTests

FROM eclipse-temurin:21-jre-alpine
ARG VERSION=dev
ENV APP_VERSION=${VERSION}
RUN adduser -D -u 10001 appuser
WORKDIR /app
COPY --from=builder /build/target/kitchen-worker-1.0.0.jar /app/worker.jar
USER appuser
HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 \
  CMD sh -c 'test -f /tmp/heartbeat && [ $(( $(date +%s) - $(cat /tmp/heartbeat) )) -lt 25 ]'
CMD ["java", "-jar", "/app/worker.jar"]
