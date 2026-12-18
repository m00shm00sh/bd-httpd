package com.moshy.jchirp.exceptions;

import lombok.extern.slf4j.Slf4j;
import org.slf4j.MDC;
import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.ExceptionHandler;
import org.springframework.web.bind.annotation.RestControllerAdvice;
import org.springframework.web.server.ServerWebInputException;

import java.util.Map;

@RestControllerAdvice
@Slf4j
public class ApiExceptionHandler {
    @ExceptionHandler(AuthenticationException.class)
    public ResponseEntity<Map<String, String>> unauthorized(Exception ex) {
        return response(HttpStatus.UNAUTHORIZED, "unauthorized", ex);
    }

    @ExceptionHandler(InvalidRequestException.class)
    public ResponseEntity<Map<String, String>> invalidRequest(InvalidRequestException ex) {
        return response(HttpStatus.BAD_REQUEST, ex.getMessage(), ex);
    }

    @ExceptionHandler(ChirpTooLongException.class)
    public ResponseEntity<Map<String, String>> chirpTooLong(Exception ex) {
        return response(HttpStatus.BAD_REQUEST, "chirp is too long", ex);
    }

    @ExceptionHandler(DuplicateEmailException.class)
    public ResponseEntity<Map<String, String>> duplicateEmail(Exception ex) {
        return response(HttpStatus.BAD_REQUEST, "email already exists", ex);
    }

    @ExceptionHandler(ForbiddenOperationException.class)
    public ResponseEntity<Map<String, String>> forbidden(Exception ex) {
        return response(HttpStatus.FORBIDDEN, "forbidden", ex);
    }

    @ExceptionHandler(NoSuchChirpException.class)
    public ResponseEntity<Map<String, String>> notFound(Exception ex) {
        return response(HttpStatus.NOT_FOUND, "chirp not found", ex);
    }

    @ExceptionHandler(ServerWebInputException.class)
    public ResponseEntity<Map<String, String>> badInput(Exception ex) {
        return response(HttpStatus.BAD_REQUEST, "invalid request", ex);
    }

    @ExceptionHandler(Exception.class)
    public ResponseEntity<Map<String, String>> unexpected(Exception ex) {
        log.error("unhandled request failure request_id={}", MDC.get("requestId"), ex);
        return ResponseEntity.status(HttpStatus.INTERNAL_SERVER_ERROR)
                .body(Map.of("error", "internal server error"));
    }

    private ResponseEntity<Map<String, String>> response(HttpStatus status, String message, Exception ex) {
        log.warn(
                "request rejected request_id={} status={} error={}",
                MDC.get("requestId"), status.value(), ex.toString()
        );
        return ResponseEntity.status(status).body(Map.of("error", message));
    }
}
