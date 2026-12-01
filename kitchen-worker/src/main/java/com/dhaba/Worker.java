package com.dhaba;

import java.nio.file.Files;
import java.nio.file.Path;
import java.sql.Connection;
import java.sql.DriverManager;
import java.sql.PreparedStatement;
import java.sql.ResultSet;
import java.sql.SQLException;
import java.time.Duration;
import java.time.Instant;
import java.util.Objects;

public class Worker {
    private static final Duration COOKING_DELAY = Duration.ofSeconds(10);
    private static final Duration POLL_INTERVAL = Duration.ofSeconds(1);
    private static final Duration RECONNECT_INTERVAL = Duration.ofSeconds(5);

    public static void main(String[] args) throws Exception {
        String version = System.getenv().getOrDefault("APP_VERSION", "dev");
        Path heartbeat = Path.of("/tmp/heartbeat");
        String host = requiredEnv("DB_HOST");
        String port = System.getenv().getOrDefault("DB_PORT", "5432");
        String database = requiredEnv("POSTGRES_DB");
        String user = requiredEnv("POSTGRES_USER");
        String password = requiredEnv("POSTGRES_PASSWORD");
        String jdbcUrl = "jdbc:postgresql://" + host + ":" + port + "/" + database + "?sslmode=disable";

        System.out.println("kitchen-worker started, version=" + version);
        Connection connection = connectWithRetry(jdbcUrl, user, password, heartbeat);
        try {
            while (!Thread.currentThread().isInterrupted()) {
                writeHeartbeat(heartbeat);
                try {
                    if (processNextOrder(connection, COOKING_DELAY)) {
                        writeHeartbeat(heartbeat);
                    }
                } catch (SQLException e) {
                    System.err.println("order processing failed; reconnecting: " + e.getMessage());
                    closeQuietly(connection);
                    connection = connectWithRetry(jdbcUrl, user, password, heartbeat);
                }
                Thread.sleep(POLL_INTERVAL.toMillis());
            }
        } finally {
            connection.close();
        }
    }

    private static String requiredEnv(String name) {
        String value = System.getenv(name);
        if (value == null || value.isBlank()) {
            throw new IllegalStateException(name + " must be set");
        }
        return value;
    }

    private static Connection connectWithRetry(String jdbcUrl, String user, String password, Path heartbeat)
            throws InterruptedException, java.io.IOException {
        while (!Thread.currentThread().isInterrupted()) {
            writeHeartbeat(heartbeat);
            try {
                return DriverManager.getConnection(jdbcUrl, user, password);
            } catch (SQLException e) {
                System.err.println("PostgreSQL unavailable; retrying: " + e.getMessage());
                Thread.sleep(RECONNECT_INTERVAL.toMillis());
            }
        }
        throw new InterruptedException("worker was interrupted while connecting to PostgreSQL");
    }

    private static boolean processNextOrder(Connection connection, Duration cookingDelay)
            throws SQLException, InterruptedException {
        Objects.requireNonNull(connection, "connection");
        Objects.requireNonNull(cookingDelay, "cookingDelay");

        connection.setAutoCommit(false);
        try {
            long orderId;
            String item;
            try (PreparedStatement select = connection.prepareStatement(
                    "SELECT id, item FROM orders WHERE status = 'new' ORDER BY id ASC LIMIT 1 FOR UPDATE SKIP LOCKED");
                 ResultSet result = select.executeQuery()) {
                if (!result.next()) {
                    connection.commit();
                    return false;
                }
                orderId = result.getLong("id");
                item = result.getString("item");
            }

            Thread.sleep(cookingDelay.toMillis());

            try (PreparedStatement update = connection.prepareStatement(
                    "UPDATE orders SET status = 'ready' WHERE id = ? AND status = 'new'")) {
                update.setLong(1, orderId);
                if (update.executeUpdate() != 1) {
                    throw new SQLException("order " + orderId + " was not updated");
                }
            }
            connection.commit();
            System.out.println("order #" + orderId + " (" + item + ") is ready");
            return true;
        } catch (SQLException | InterruptedException e) {
            try {
                connection.rollback();
            } catch (SQLException rollbackError) {
                e.addSuppressed(rollbackError);
            }
            throw e;
        } finally {
            connection.setAutoCommit(true);
        }
    }

    private static void writeHeartbeat(Path heartbeat) throws java.io.IOException {
        Files.writeString(heartbeat, String.valueOf(Instant.now().getEpochSecond()));
    }

    private static void closeQuietly(Connection connection) {
        try {
            connection.close();
        } catch (SQLException e) {
            System.err.println("failed to close PostgreSQL connection: " + e.getMessage());
        }
    }
}
