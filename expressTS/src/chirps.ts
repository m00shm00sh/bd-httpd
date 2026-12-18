import { Request, Response } from 'express'

import { getUserFromRequest } from './auth'
import { BadRequest, NotFound } from './errors'
import { ChirpRequestSchema } from './models'
import { createChirp, getChirps, getChirpById, deleteChirp } from './db/chirp-queries' 

const UUID_PATTERN = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i
const profane = new Set<string>([
	'kerfuffle',
	'sharbert',
	'fornax'
])

const validateUuid = (value: unknown): string => {
	if (typeof value !== 'string' || !UUID_PATTERN.test(value))
		throw new BadRequest('invalid id')
	return value
}

export const handleCreateChirp = async (req: Request, res: Response): Promise<void> => {
	if (typeof req.body === 'undefined')
		throw new Error('missing json middleware')
	const u = getUserFromRequest(req)
	const params = ChirpRequestSchema.parse(req.body)

	const cleaned = params.body
		.split(' ')
		.map(e => profane.has(e.toLowerCase()) ? '****' : e)
		.join(' ')

	const r = await createChirp({ body: cleaned }, u)
	res.status(201).json(r)
}

export const handleGetChirps = async (req: Request, res: Response): Promise<void> => {
	const rawAuthorId = req.query.author_id
	let authorId: string | undefined
	if (rawAuthorId !== undefined) {
		if (typeof rawAuthorId !== 'string' || !UUID_PATTERN.test(rawAuthorId))
			throw new BadRequest('invalid author_id')
		authorId = rawAuthorId
	}
	const rawSort = req.query.sort
	let sort = 1
	if (rawSort !== undefined) {
		if (rawSort === 'asc')
			sort = 1
		else if (rawSort === 'desc')
			sort = -1
		else
			throw new BadRequest('invalid sort')
	}
	const r = await getChirps({ uid: authorId, sort })
	res.json(r)
}

export const handleGetChirpById = async (req: Request, res: Response): Promise<void> => {
	const id = validateUuid(req.params.id)
	const chirp = await getChirpById(id)
	if (!chirp)
		throw new NotFound('no such chirp')
	res.json(chirp)
}

export const handleDeleteChirp = async (req: Request, res: Response): Promise<void> => {
	const u = getUserFromRequest(req)
	const id = validateUuid(req.params.id)
	const chirp = await getChirpById(id)
	if (!chirp) {
		res.status(404).end()
		return
	}
	if (chirp.userId !== u) {
		res.status(403).end()
		return
	}
	await deleteChirp(id)
	res.status(204).end()
}
