package com.moshy.jchirp.util;

import com.moshy.jchirp.exceptions.ChirpTooLongException;
import com.moshy.jchirp.exceptions.InvalidRequestException;

import java.util.regex.Pattern;

public final class Validators {
    private static final Pattern EMAIL = Pattern.compile("^[^@\\s]+@[^@\\s]+\\.[^@\\s]+$");
    private static final int MAX_EMAIL_LENGTH = 254;
    private static final int MAX_CHIRP_LENGTH = 140;

    private Validators() {
    }

    public static void validateEmail(String value) {
        if (value == null || value.length() > MAX_EMAIL_LENGTH || !EMAIL.matcher(value).matches()) {
            throw new InvalidRequestException("invalid email");
        }
    }

    public static void validateNewPassword(String value) {
        validatePassword(value);
    }

    public static void validateLoginPassword(String value) {
        validatePassword(value);
    }

    private static void validatePassword(String value) {
        if (value == null || value.isBlank()) {
            throw new InvalidRequestException("invalid password");
        }
    }

    public static void validateChirpBody(String value) {
        if (value == null) {
            throw new InvalidRequestException("invalid chirp body");
        }
        if (value.length() > MAX_CHIRP_LENGTH) {
            throw new ChirpTooLongException();
        }
    }
}
