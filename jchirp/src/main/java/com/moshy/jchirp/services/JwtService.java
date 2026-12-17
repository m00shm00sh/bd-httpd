package com.moshy.jchirp.services;

import io.jsonwebtoken.Claims;
import io.jsonwebtoken.JwtException;
import io.jsonwebtoken.Jwts;
import io.jsonwebtoken.security.Keys;
import jakarta.annotation.Nonnull;
import jakarta.annotation.Nullable;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.stereotype.Component;

import javax.crypto.SecretKey;
import java.nio.charset.StandardCharsets;
import java.time.Instant;
import java.time.temporal.ChronoUnit;
import java.util.Date;
import java.util.UUID;

@Component
public class JwtService {
    private final SecretKey secret;

    private final String issuer;

    public JwtService(@Value("${jwt.secret}") String secret, @Value("${jwt.issuer}") String issuer) {
        if (issuer == null || issuer.isBlank())
            throw new IllegalStateException("JWT issuer must not be blank");
        this.issuer = issuer;
        this.secret = getSignKey(secret);
    }

    public String generateToken(UUID uid) {
        var now = Instant.now();
        var exp = now.plus(1, ChronoUnit.HOURS);

        return Jwts.builder()
            .subject(uid.toString())
            .issuer(issuer)
            .issuedAt(Date.from(now))
            .expiration(Date.from(exp))
            .signWith(secret, Jwts.SIG.HS256)
            .compact();
    }

    private SecretKey getSignKey(String fromConfig) {
        if (fromConfig == null || fromConfig.isBlank())
            throw new IllegalStateException("JWT secret must not be blank");
        byte[] bytes = fromConfig.getBytes(StandardCharsets.UTF_8);
        if (bytes.length < 32)
            throw new IllegalStateException("JWT secret must be at least 32 bytes");
        return Keys.hmacShaKeyFor(bytes);
    }

    private Claims extractClaims(String jwt) {
        var jws = Jwts.parser()
            .verifyWith(secret)
            .build()
            .parseSignedClaims(jwt);
        if (!"HS256".equals(jws.getHeader().getAlgorithm()))
            throw new JwtException("invalid algorithm");
        var claims = jws.getPayload();
        if (!issuer.equals(claims.getIssuer()))
            throw new JwtException("invalid issuer");
        return claims;
    }

    public @Nullable String getUserFromToken(@Nonnull String token) {
        try {
            var subject = extractClaims(token).getSubject();
            if (subject == null || subject.isBlank())
                return null;
            UUID.fromString(subject);
            return subject;
        } catch (JwtException | IllegalArgumentException ex) {
            return null;
        }
    }
}

