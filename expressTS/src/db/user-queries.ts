import { and, desc, eq, sql } from 'drizzle-orm'
import { db } from '../queries'
import { users } from './schema' 

import type { HashedPassword } from '../auth'
import { BadRequest } from '../errors'
import { PostgresError } from 'pg-error-enum'
import type { UserRequestForStorage, UserResponse } from '../models'

const isUniqueViolation = (e: unknown): boolean => {
	let current = e
	for (let depth = 0; depth < 4; depth++) {
		if (typeof current !== 'object' || current === null)
			return false
		const err = current as { code?: unknown; cause?: unknown }
		if (err.code === PostgresError.UNIQUE_VIOLATION)
			return true
		current = err.cause
	}
	return false
}

export const createUser = async (u: UserRequestForStorage): Promise<UserResponse> => {
	try {
		const [row] = await db.insert(users)
			.values({ email: u.email,
				  pass: u.password.value,
				})
			.returning({ id: users.id,
				     createdAt: users.createdAt,
				     updatedAt: users.updatedAt,
				     isChirpyRed: users.isChirpyRed,
				   })
		return { email: u.email,
			 id: row.id,
			 createdAt: row.createdAt,
			 updatedAt: row.updatedAt,
			 isChirpyRed: row.isChirpyRed,
		}
	} catch (e) {
		if (isUniqueViolation(e))
			throw new BadRequest('email already exists')
		throw e
	}
}
		 
export const findUserByEmail = async (
	email: string
): Promise<UserResponse & { password: HashedPassword } | undefined> => {
	const row_ = await db.select({ id: users.id,
			     	        createdAt: users.createdAt,
			     		updatedAt: users.updatedAt,
			     		isChirpyRed: users.isChirpyRed,
					password: users.pass,
					email: users.email,
			   })
		.from(users)
		.where(eq(users.email, email))
		.limit(1)
	if (row_.length < 1)
		return undefined
	const {password, ...r} = row_[0]
	return {...r, password: { value: password }}
}

export const updateUser = async (u: UserRequestForStorage, id: string): Promise<void> => {
	try {
		await db.update(users)
			.set({	email: u.email,
				pass: u.password.value
			})
			.where(eq(users.id, id))
	} catch (e) {
		if (isUniqueViolation(e))
			throw new BadRequest('email already exists')
		throw e
	}
}

export const upgradeUserToRed = async (id: string): Promise<boolean> => {
	const rows = await db.update(users)
		.set({ isChirpyRed: true })
		.where(eq(users.id, id))
		.returning({ red: users.isChirpyRed })
	
	return rows.length == 1
}
		 
export const deleteUsers = async () => {
	await db.delete(users)
}

export const userExists = async (id: string): Promise<boolean> => {
	const rows = await db.select({ id: users.id }).from(users)
		.where(eq(users.id, id))
		.limit(1)
	return rows.length === 1
}

