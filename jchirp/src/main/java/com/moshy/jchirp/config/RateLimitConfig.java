package com.moshy.jchirp.config;

import com.moshy.jchirp.filters.RateLimitFilter;
import com.moshy.jchirp.ratelimit.TokenBucketRateLimiter;
import org.springframework.boot.web.servlet.FilterRegistrationBean;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import org.springframework.core.Ordered;

@Configuration
class RateLimitConfig {
    @Bean
    public FilterRegistrationBean<RateLimitFilter> rateLimitFilter(TokenBucketRateLimiter limiter) {
        var registration = new FilterRegistrationBean<>(new RateLimitFilter(limiter));
        registration.addUrlPatterns("/*");
        registration.setOrder(Ordered.HIGHEST_PRECEDENCE);
        return registration;
    }
}
