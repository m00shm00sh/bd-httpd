from sqlalchemy import MetaData, Table, Column, ForeignKey, \
    BOOLEAN, TEXT, TIMESTAMP, UUID, VARCHAR, text

metadata = MetaData()

_now = text("(datetime('now', 'subsec'))")

Users = Table(
    'users', metadata,
    Column('id', UUID, primary_key=True),
    Column('created_at', TIMESTAMP, nullable=False, server_default=_now),
    Column('updated_at', TIMESTAMP, nullable=False, server_default=_now),
    Column('email', TEXT, nullable=False, unique=True),
    Column('pass', TEXT, nullable=False, server_default=''),
    Column('is_chirpy_red', BOOLEAN, nullable=False, server_default=text('false')),
)

Chirps = Table(
    'chirps', metadata,
    Column('id', UUID, primary_key=True),
    Column('created_at', TIMESTAMP, nullable=False, server_default=_now),
    Column('updated_at', TIMESTAMP, nullable=False, server_default=_now),
    Column('body', TEXT, nullable=False),
    Column('user_id', UUID, ForeignKey(Users.c.id, ondelete='CASCADE'), nullable=False),
)

Refresh_tokens = Table(
    'refresh_tokens', metadata,
    Column('token', VARCHAR(64), primary_key=True),
    Column('created_at', TIMESTAMP, nullable=False, server_default=_now),
    Column('updated_at', TIMESTAMP, nullable=False, server_default=_now),
    Column('user_id', UUID, ForeignKey(Users.c.id, ondelete='CASCADE'), nullable=False),
    Column('expires_at', TIMESTAMP, nullable=False),
    Column('revoked_at', TIMESTAMP),
)
