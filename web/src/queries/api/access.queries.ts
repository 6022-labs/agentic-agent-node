import axios from "axios"

import type {
  AccessGrant,
  CreateAccessGrantRequest,
  CreateAccessGrantResponse,
  ListAccessGrantsResponse,
  MyAccess,
  UpdateAccessGrantRequest,
} from "@/models/access-grant"

// GET /access/me — open to every signed-in caller.
export const getMyAccess = async () => {
  return await axios.get<MyAccess>("/access/me")
}

// GET /access/grants
export const listAccessGrants = async () => {
  return await axios.get<ListAccessGrantsResponse>("/access/grants")
}

// POST /access/grants — 201, 409 agent_not_minted before mint.
export const createAccessGrant = async (request: CreateAccessGrantRequest) => {
  return await axios.post<CreateAccessGrantResponse>("/access/grants", request)
}

// PUT /access/grants/{id} — 409 system_grant for the owner and agent wallets.
export const updateAccessGrant = async (
  id: string,
  request: UpdateAccessGrantRequest
) => {
  return await axios.put<AccessGrant>(`/access/grants/${id}`, request)
}

// DELETE /access/grants/{id} — 204
export const deleteAccessGrant = async (id: string) => {
  return await axios.delete(`/access/grants/${id}`)
}
