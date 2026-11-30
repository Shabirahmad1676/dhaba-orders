package com.dhaba;

import java.nio.file.Files;
import java.nio.file.Path;
import java.time.Instant;

public class Worker {
    public static void main(String[] args) throws Exception {
        String version = System.getenv().getOrDefault("APP_VERSION", "dev");
        Path heartbeat = Path.of("/tmp/heartbeat");
        System.out.println("kitchen-worker started, version=" + version);
        while (true) {
            Files.writeString(heartbeat, String.valueOf(Instant.now().getEpochSecond()));
            Thread.sleep(10_000);
        }
    }
}

// build v1 for ecr
