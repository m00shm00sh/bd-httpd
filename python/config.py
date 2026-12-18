from datetime import timedelta
from functools import lru_cache
from pydantic import field_validator
from pydantic_settings import BaseSettings, SettingsConfigDict

class Config(BaseSettings):
    db_url: str
    is_dev: bool = False
    jwt_secret: str
    jwt_issuer: str
    polka_key: str
    jwt_exp: timedelta = timedelta(hours=1)
    refresh_exp: timedelta = timedelta(days=60)
    rate_limit_max_requests: int = 100
    rate_limit_window_secs: int = 60

    @field_validator("jwt_secret")
    @classmethod
    def validate_jwt_secret(cls, v: str) -> str:
        if len(v.encode("utf-8")) < 32:
            raise ValueError("JWT_SECRET must be at least 32 bytes")
        return v

    @field_validator("jwt_issuer")
    @classmethod
    def validate_jwt_issuer(cls, v: str) -> str:
        if not v.strip():
            raise ValueError("JWT_ISSUER must not be blank")
        return v

    @field_validator("polka_key")
    @classmethod
    def validate_polka_key(cls, v: str) -> str:
        if not v:
            raise ValueError("POLKA_KEY must not be empty")
        return v

    @field_validator("rate_limit_max_requests", "rate_limit_window_secs")
    @classmethod
    def validate_positive(cls, v: int) -> int:
        if v <= 0:
            raise ValueError("rate limit values must be positive")
        return v

    model_config = SettingsConfigDict(env_file=".env")

@lru_cache
def get_config():
    return Config()
