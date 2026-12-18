package com.moshy.jchirp.responses;

import com.fasterxml.jackson.annotation.JsonProperty;
import com.moshy.jchirp.entities.Chirp;
import lombok.Data;
import lombok.NoArgsConstructor;
import java.time.OffsetDateTime;
import java.time.ZoneOffset;
import java.util.UUID;

@Data
@NoArgsConstructor
public class ChirpResponse {

    private UUID id;
    @JsonProperty("created_at")
    private OffsetDateTime createdAt;
    @JsonProperty("updated_at")
    private OffsetDateTime updatedAt;

    private String body;

    @JsonProperty("user_id")
    private UUID userId;

    public ChirpResponse(Chirp c) {
        this.id = c.getId();
        this.createdAt = c.getCreatedAt().atOffset(ZoneOffset.UTC);
        this.updatedAt = c.getUpdatedAt().atOffset(ZoneOffset.UTC);
        this.body = c.getBody();
        this.userId = c.getUser().getId();
    }
}
