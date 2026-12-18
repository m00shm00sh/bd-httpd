package com.moshy.jchirp.services;

import com.moshy.jchirp.entities.User;
import com.moshy.jchirp.exceptions.DuplicateEmailException;
import com.moshy.jchirp.repositories.UserRepository;
import lombok.AllArgsConstructor;
import org.springframework.context.annotation.Primary;
import org.springframework.dao.DataIntegrityViolationException;
import org.springframework.security.core.userdetails.UserDetails;
import org.springframework.security.core.userdetails.UserDetailsService;
import org.springframework.security.core.userdetails.UsernameNotFoundException;
import org.springframework.security.crypto.password.PasswordEncoder;
import org.springframework.stereotype.Service;

import java.util.Locale;
import java.util.UUID;

@AllArgsConstructor
@Primary
@Service
public class UserService implements UserDetailsService {

    private final UserRepository repository;

    private final PasswordEncoder encoder;

    public User findUserById(UUID id) {
        return repository.findById(id).orElseThrow(() -> new UsernameNotFoundException("no match for id"));
    }

    public User findUserByEmail(String email) {
        return repository.findByEmail(email).orElseThrow(() -> new UsernameNotFoundException("no match for email"));
    }

    @Override
    public UserDetails loadUserByUsername(String username) throws UsernameNotFoundException {
        final UUID id;
        try {
            id = UUID.fromString(username);
        } catch (IllegalArgumentException ex) {
            throw new UsernameNotFoundException("invalid user id", ex);
        }
        var user = findUserById(id);
        return new UserInfoDetails(user);
    }
    public boolean passwordMatches(User user, String rawPassword) {
        return rawPassword != null && encoder.matches(rawPassword, user.getPassword());
    }

    private static boolean isUniqueConstraintViolation(DataIntegrityViolationException ex) {
        var cause = ex.getMostSpecificCause();
        var message = cause != null ? cause.getMessage() : ex.getMessage();
        if (message == null)
            return false;
        var lower = message.toLowerCase(Locale.ROOT);
        return lower.contains("unique constraint") || lower.contains("duplicate key");
    }

    public User addUser(User u) {
        u.setPassword(encoder.encode(u.getPassword()));
        try {
            u = repository.saveAndFlush(u);
        } catch (DataIntegrityViolationException ex) {
            if (isUniqueConstraintViolation(ex))
                throw new DuplicateEmailException();
            throw ex;
        }
        repository.refresh(u);
        return u;
    }
}
