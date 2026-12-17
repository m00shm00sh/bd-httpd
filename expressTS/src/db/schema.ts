import { sql } from "drizzle-orm"
import { pgTable, timestamp, uuid, boolean, text, varchar } from "drizzle-orm/pg-core"

const _timestamp = {
	createdAt: timestamp('created_at', { withTimezone: true }).notNull().defaultNow(),
	updatedAt: timestamp('updated_at', { withTimezone: true }).notNull().defaultNow(),
}
const _idTimestamp = {
	id: uuid('id').default(sql`uuidv7()`).notNull().primaryKey(),
	..._timestamp,
}

export const users = pgTable("users", {
	..._idTimestamp,
	email: text('email').notNull().unique(),
	pass: text('pass').notNull().default(""),
	isChirpyRed: boolean('is_chirpy_red').notNull().default(false),
})

export const chirps = pgTable("chirps", {
	..._idTimestamp,
	body: text('body').notNull(),
	userId: uuid('user_id').notNull().references(() => users.id, {onDelete: 'cascade'}),
})

export const refreshes = pgTable("refresh_tokens", {
	token: varchar('token', { length: 64 }).notNull().primaryKey(),
	..._timestamp,
	userId: uuid('user_id').notNull().references(() => users.id, {onDelete: 'cascade'}),
	expiresAt: timestamp('expires_at', { withTimezone: true }).notNull(),
	revokedAt: timestamp('revoked_at', { withTimezone: true })
})
