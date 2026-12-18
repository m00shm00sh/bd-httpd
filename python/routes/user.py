import sqlite3

from fastapi import APIRouter, HTTPException
from sqlalchemy.exc import IntegrityError

from deps import auth_jwtcreate_dep, auth_jwtuser_dep, db_dep
from models import UserRequest, UserResponse, UserResponseWithToken, UserEntry
from sql import user_queries as uq
from sql.refresh_queries import create_refresh_token

from ._util import require_not_none

router = APIRouter()

_UNIQUE_CONSTRAINT_CODES = {
    getattr(sqlite3, "SQLITE_CONSTRAINT_UNIQUE", 2067),
    getattr(sqlite3, "SQLITE_CONSTRAINT_PRIMARYKEY", 1555),
}


def _is_unique_violation(ex: IntegrityError) -> bool:
    orig = ex.orig
    if getattr(orig, "sqlite_errorcode", None) in _UNIQUE_CONSTRAINT_CODES:
        return True
    if getattr(orig, "sqlstate", None) == "23505":
        return True
    message = str(orig).lower()
    return "unique constraint failed" in message or "duplicate key" in message


@router.post("/api/users", status_code=201)
async def register_user(u: UserRequest, db: db_dep) -> UserResponse:
    try:
        return await uq.create_user(db, UserEntry.from_request(u))
    except IntegrityError as ex:
        if _is_unique_violation(ex):
            raise HTTPException(400, "email already exists") from ex
        raise

@router.put("/api/users")
async def update_user(u: UserRequest, uid: auth_jwtuser_dep, db: db_dep) -> UserResponse:
    try:
        return await uq.update_user(db, uid, UserEntry.from_request(u))
    except IntegrityError as ex:
        if _is_unique_violation(ex):
            raise HTTPException(400, "email already exists") from ex
        raise

@router.post("/api/login")
async def login_user(u: UserRequest, db: db_dep, gen_jwt: auth_jwtcreate_dep) -> UserResponseWithToken:
    u_loginentry, u_resp = require_not_none(await uq.get_user_by_email(db, u.email),
                                            HTTPException, 401, 'bad login')
    if not u_loginentry.test_password(u.password.get_secret_value()):
        raise HTTPException(401, 'bad login')
    u_resp.email = u.email
    access = gen_jwt(u_resp.id)
    refresh = await create_refresh_token(db, u_resp.id)
    return UserResponseWithToken.from_response(u_resp, access, refresh)
