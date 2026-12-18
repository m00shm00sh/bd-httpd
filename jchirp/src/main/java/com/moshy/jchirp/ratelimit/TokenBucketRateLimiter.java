package com.moshy.jchirp.ratelimit;

import com.github.benmanes.caffeine.cache.Cache;
import com.github.benmanes.caffeine.cache.Caffeine;
import io.github.bucket4j.Bucket;
import io.github.bucket4j.ConsumptionProbe;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.stereotype.Component;

import java.time.Duration;

@Component
public class TokenBucketRateLimiter {
    public record Decision(boolean allowed, long retryAfterSeconds) { }

    private final int maxRequests;
    private final long windowSeconds;
    private final Cache<String, Bucket> buckets;

    public TokenBucketRateLimiter(
            @Value("${RATE_LIMIT_MAX_REQUESTS:${rate-limit.max-requests:100}}") int maxRequests,
            @Value("${RATE_LIMIT_WINDOW_SECS:${rate-limit.window-secs:60}}") long windowSeconds,
            @Value("${RATE_LIMIT_MAX_ENTRIES:${rate-limit.max-entries:100000}}") long maxEntries
    ) {
        if (maxRequests <= 0)
            throw new IllegalArgumentException("rate limit max requests must be positive");
        if (windowSeconds <= 0)
            throw new IllegalArgumentException("rate limit window must be positive");
        if (maxEntries <= 0)
            throw new IllegalArgumentException("rate limit max entries must be positive");
        this.maxRequests = maxRequests;
        this.windowSeconds = windowSeconds;
        this.buckets = Caffeine.newBuilder()
                .maximumSize(maxEntries)
                .expireAfterAccess(Duration.ofSeconds(windowSeconds))
                .build();
    }

    public Decision check(String key) {
        var bucket = buckets.get(key, this::newBucket);
        ConsumptionProbe probe = bucket.tryConsumeAndReturnRemaining(1);
        if (probe.isConsumed())
            return new Decision(true, 0);
        long waitNanos = probe.getNanosToWaitForRefill();
        long retryAfter = Math.max(1, (waitNanos + 999_999_999L) / 1_000_000_000L);
        return new Decision(false, retryAfter);
    }

    public void reset() {
        buckets.invalidateAll();
    }

    private Bucket newBucket(String key) {
        return Bucket.builder()
            .addLimit(limit -> limit
                .capacity(maxRequests)
                .refillGreedy(maxRequests, Duration.ofSeconds(windowSeconds)))
            .build();
    }
}
