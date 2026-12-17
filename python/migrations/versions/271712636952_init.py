"""init

Revision ID: 271712636952
Revises:
Create Date: 2025-06-30 23:33:56.730823

"""
from typing import Sequence, Union

import sqlalchemy as sa
from alembic import op


# revision identifiers, used by Alembic.
revision: str = '271712636952'
down_revision: Union[str, Sequence[str], None] = None
branch_labels: Union[str, Sequence[str], None] = None
depends_on: Union[str, Sequence[str], None] = None

_now = sa.text("(datetime('now', 'subsec'))")


def _set_mtime_trigger(table: str, key: str) -> str:
    return f"""
        CREATE TRIGGER {table}_set_mtime AFTER UPDATE ON {table}
        FOR EACH ROW
        WHEN NEW.updated_at IS NULL OR NEW.updated_at IS OLD.updated_at
        BEGIN
            UPDATE {table}
            SET updated_at = datetime('now', 'subsec')
            WHERE {key} = NEW.{key};
        END;
    """


def upgrade() -> None:
    op.create_table(
        'users',
        sa.Column('id', sa.UUID(), primary_key=True, nullable=False),
        sa.Column('created_at', sa.TIMESTAMP(), nullable=False, server_default=_now),
        sa.Column('updated_at', sa.TIMESTAMP(), nullable=False, server_default=_now),
        sa.Column('email', sa.TEXT(), nullable=False, unique=True),
        sa.Column('pass', sa.TEXT(), nullable=False, server_default=''),
        sa.Column(
            'is_chirpy_red', sa.BOOLEAN(), nullable=False, server_default=sa.text('false')
        ),
    )
    op.create_table(
        'chirps',
        sa.Column('id', sa.UUID(), primary_key=True, nullable=False),
        sa.Column('created_at', sa.TIMESTAMP(), nullable=False, server_default=_now),
        sa.Column('updated_at', sa.TIMESTAMP(), nullable=False, server_default=_now),
        sa.Column('body', sa.TEXT(), nullable=False),
        sa.Column(
            'user_id',
            sa.UUID(),
            sa.ForeignKey('users.id', ondelete='CASCADE'),
            nullable=False,
        ),
    )
    op.create_table(
        'refresh_tokens',
        sa.Column('token', sa.VARCHAR(64), primary_key=True, nullable=False),
        sa.Column('created_at', sa.TIMESTAMP(), nullable=False, server_default=_now),
        sa.Column('updated_at', sa.TIMESTAMP(), nullable=False, server_default=_now),
        sa.Column(
            'user_id',
            sa.UUID(),
            sa.ForeignKey('users.id', ondelete='CASCADE'),
            nullable=False,
        ),
        sa.Column('expires_at', sa.TIMESTAMP(), nullable=False),
        sa.Column('revoked_at', sa.TIMESTAMP(), nullable=True),
    )
    for table, key in (('users', 'id'), ('chirps', 'id'), ('refresh_tokens', 'token')):
        op.execute(sa.text(_set_mtime_trigger(table, key)))


def downgrade() -> None:
    for table in ('refresh_tokens', 'chirps', 'users'):
        op.execute(sa.text(f'DROP TRIGGER {table}_set_mtime'))
    for table in ('refresh_tokens', 'chirps', 'users'):
        op.drop_table(table)
