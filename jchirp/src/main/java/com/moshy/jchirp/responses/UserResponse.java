package com.moshy.jchirp.responses;

import com.fasterxml.jackson.annotation.JsonProperty;
import com.moshy.jchirp.entities.User;
import lombok.Data;
import lombok.NoArgsConstructor;

import java.time.OffsetDateTime;
import java.time.ZoneOffset;
import java.util.UUID;

/* we need a UserResponse because User (Entity) uses Entity references instead of raw UUIDs, making the result
 * JSON invalid
 */
@Data
@NoArgsConstructor
public class UserResponse {
    private UUID id;
    @JsonProperty("created_at")
    private OffsetDateTime createdAt;
    @JsonProperty("updated_at")
    private OffsetDateTime updatedAt;
    private String email;
    // use the boxed boolean so lombok generates getIsChirpyRed, setIsChirpyRed
    @JsonProperty("is_chirpy_red")
    private Boolean isChirpyRed;

    public UserResponse(User u) {
        this.id = u.getId();
        this.createdAt = u.getCreatedAt().atOffset(ZoneOffset.UTC);
        this.updatedAt = u.getUpdatedAt().atOffset(ZoneOffset.UTC);
        this.email = u.getEmail();
        this.isChirpyRed = u.isChirpyRed();
    }
}
