import { z } from 'zod' 
import type { HashedPassword } from './auth'
import { hashPassword, checkPassword } from './auth'

export const UserRequestSchema = z.object({
	email: z.string().email().max(254),
	password: z.string().refine(
		value => value.trim().length > 0,
		{ message: 'invalid password' }
	)
})
export type UserRequest = z.infer<typeof UserRequestSchema>
export type UserRequestForStorage = {
	email: string
	password: HashedPassword
}

export const toStorage = async (e: UserRequest): Promise<UserRequestForStorage> => 
	({
		email: e.email,
		password: await hashPassword(e.password),
	})

export type UserResponse = {
	id: string
	createdAt: Date
	updatedAt: Date
	email: string
	isChirpyRed: boolean
}

export type UserResponseWithToken = UserResponse & {
	token: string
	refreshToken: string
}

export const ChirpRequestSchema = z.object({
	body: z.string().max(140),
})
export type ChirpRequest = z.infer<typeof ChirpRequestSchema>

export type ChirpResponse = {
	id: string
	createdAt: Date
	updatedAt: Date
	body: string
	userId: string
}

export type RefreshResponse = {
	token: string
}

export const PolkaHookSchema = z.object({
	event: z.string().min(1).max(128),
	data: z.object({
		user_id: z.string().uuid()
	})
})
export type PolkaHook = z.infer<typeof PolkaHookSchema>
