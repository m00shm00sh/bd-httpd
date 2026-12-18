from uuid import UUID

from pydantic import BaseModel, Field

class PolkaData(BaseModel):
    user_id: UUID

class PolkaHook(BaseModel):
    event: str = Field(min_length=1, max_length=128)
    data: PolkaData
