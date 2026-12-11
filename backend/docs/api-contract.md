# Dogwalk API contract

Covers every route currently registered in `internal/app.Wire`. Base URL is
`http://localhost:8080` locally; every route below is under `/api/v1` unless
noted.

There are no account roles. Every account can book walks as a pet owner, and
is a walker if it has a [walker profile](#4-walker-profile-mewalker-profile).
Where an action belongs to one side of a booking (pay: its owner;
accept/reject/start/owner-missing/end: its walker; cancel and chat: either), that's
decided by the booking's `owner_id` / `walker_id`, and anyone else gets
`404 booking_not_found`.

| Method | Path | Auth | Success |
|---|---|---|---|
| POST | `/auth/register` | – | 201 |
| POST | `/auth/login` | – | 200 |
| GET | `/me` | cookie | 200 |
| PUT | `/me` | cookie | 200 |
| POST | `/me/avatar` | cookie | 200 |
| DELETE | `/me/avatar` | cookie | 200 |
| POST | `/me/walker-profile` | cookie | 201 |
| GET | `/me/walker-profile` | cookie | 200 |
| PUT | `/me/walker-profile` | cookie | 200 |
| PUT | `/me/walker-profile/accepting-bookings` | cookie | 200 |
| GET | `/users/:id` | cookie | 200 |
| POST | `/dogs` | cookie | 201 |
| GET | `/dogs` | cookie | 200 |
| GET | `/dogs/:id` | cookie | 200 |
| PUT | `/dogs/:id` | cookie | 200 |
| DELETE | `/dogs/:id` | cookie | 204 |
| POST | `/dogs/:id/avatar` | cookie | 200 |
| DELETE | `/dogs/:id/avatar` | cookie | 200 |
| GET | `/walkers` | cookie | 200 |
| POST | `/bookings` | cookie | 201 |
| GET | `/bookings` | cookie | 200 |
| GET | `/bookings/past` | cookie | 200 |
| GET | `/bookings/:id` | cookie | 200 |
| POST | `/bookings/:id/pay` | cookie | 200 |
| POST | `/bookings/:id/cancel` | cookie | 200 |
| POST | `/bookings/:id/accept` | cookie | 200 |
| POST | `/bookings/:id/reject` | cookie | 200 |
| POST | `/bookings/:id/start` | cookie | 200 |
| POST | `/bookings/:id/owner-missing` | cookie | 200 |
| POST | `/bookings/:id/end` | cookie | 200 |
| GET | `/earnings` | cookie | 200 |
| POST | `/bookings/:id/reviews` | cookie | 201 |
| GET | `/users/:id/reviews` | cookie | 200 |
| GET | `/dogs/:id/reviews` | cookie | 200 |
| POST | `/bookings/:id/messages` | cookie | 201 |
| GET | `/bookings/:id/messages` | cookie | 200 |
| GET | `/chats` | cookie | 200 |
| GET | `/chats/unread` | cookie | 200 |
| GET | `/events` (SSE stream) | cookie | 200 |
| GET | `/push/vapid-public-key` | cookie | 200 |
| POST | `/push-subscriptions` | cookie | 204 |
| DELETE | `/push-subscriptions` | cookie | 204 |
| POST | `/webhooks/payments/:provider` | signature | 200 |
| GET | `/uploads/*` (no `/api/v1`) | – | 200 |

---

## 1. Conventions

### 1.1 Envelope

Success (200/201):

```json
{ "data": <object | array> }
```

`204 No Content` has no body at all.

Error:

```json
{
  "error": {
    "code": "snake_case_code",
    "message": "human readable message",
    "details": [ ... ]
  }
}
```

`details` is **only present on `validation_failed`** — it is omitted entirely
(never `null`) everywhere else. Clients should branch on `code`, not
`message`; messages may be reworded.

### 1.2 Status codes

| Status | Kind | Meaning |
|---|---|---|
| 400 | malformed | Body isn't parseable (bad JSON syntax, wrong JSON type, bad timestamp format, not multipart), or a webhook that can't be verified/read |
| 401 | unauthorized | Missing/invalid session, or bad login credentials |
| 404 | not_found | Resource doesn't exist **or isn't yours** (indistinguishable on purpose) |
| 409 | conflict | Request is well-formed but conflicts with current state |
| 422 | validation | A field fails a shape rule |
| 500 | internal | Server-side failure; `code` names the failing step (e.g. `dog_create_failed`) |

### 1.3 Field validation (422)

Every JSON-body route reports field failures the same way:

```json
{
  "error": {
    "code": "validation_failed",
    "message": "some fields are invalid",
    "details": [
      { "field": "email", "code": "email" },
      { "field": "password", "code": "min", "param": "8" },
      { "field": "password_confirmation", "code": "eqfield", "param": "password" }
    ]
  }
}
```

- `field` is the JSON field name; a field of a nested object is reported
  with its path, e.g. `dog.rating`.
- `code` is the rule that failed: `required`, `email`, `min`, `max`, `gt`,
  `eqfield`, `oneof`, `datetime`, `unique`.
- `param` is the rule's argument (`"8"`, `"100"`, a sibling JSON field
  name for `eqfield`, the space-separated allowed values for `oneof`, the
  expected layout for `datetime`); omitted when the rule has none.
- One entry per failing field (the first failing rule for that field).
- `min`/`max` on strings count characters (runes), on numbers the value.
- `required` on a string rejects `""`; on a number it rejects `0` unless the
  field is documented as "present" (nullable pointer), where it only rejects
  missing/`null`.

### 1.4 Malformed body (400)

Anything that fails before per-field validation can run — empty body,
invalid JSON, a string where a number is expected, a non-RFC 3339
`scheduled_at`:

```json
{ "error": { "code": "malformed_request", "message": "request body is malformed" } }
```

### 1.5 Authentication

- `register` and `login` set an **HttpOnly** cookie:
  `access_token=<JWT>; Path=/; Max-Age=<JWT_TTL seconds>; HttpOnly; SameSite=Lax`
  (not `Secure` yet — local dev is plain HTTP). The token is never in the
  response body. Browser clients must send requests with credentials
  (`fetch(..., { credentials: "include" })`).
- No refresh token; when the cookie expires the user logs in again.
- No logout endpoint exists yet.

Every authenticated route can return:

```json
// 401 — cookie missing, malformed, expired or signed with another secret
{ "error": { "code": "unauthenticated", "message": "authentication required" } }
```

Check order on an authenticated route: `401` → body (`400`/`422`) → business
rules.

### 1.6 IDs, timestamps, money, files

- IDs are integers (`int64`). A non-integer `:id` path param returns that
  resource's `404` (`dog_not_found` / `booking_not_found` / `user_not_found`),
  not a 400.
- Timestamps are RFC 3339 strings (`"2026-10-14T09:00:00Z"`).
- Money (`total_price`) is an integer in **whole rupiah** (`50000` = Rp 50.000).
- `avatar_url` is a path relative to the API host (`/uploads/avatars/<hex>.jpg`),
  or `null` when none is set.

### 1.7 Unknown routes

An unregistered path, a registered path with the wrong method, or a missing
file under `/uploads/` returns the normal error envelope:

```json
// 404
{ "error": { "code": "route_not_found", "message": "route not found" } }
```

A wrong method is a 404, not a 405 — Gin's method-not-allowed handling is off.

---

## 2. Auth

### POST `/auth/register`

Creates an account and logs it in (sets the cookie). The account can book
walks right away; it becomes a walker by creating a walker profile
(`POST /me/walker-profile`).

**Request** — `application/json`

| Field | Type | Rules |
|---|---|---|
| `email` | string | required, valid email. Trimmed + lowercased server-side |
| `password` | string | required, 8–72 chars |
| `password_confirmation` | string | required, must equal `password` |
| `name` | string | required |
| `phone` | string | required |

```json
{
  "email": "owner@example.com",
  "password": "secret123",
  "password_confirmation": "secret123",
  "name": "Budi",
  "phone": "+6281234567890"
}
```

**201 Created** + `Set-Cookie: access_token=...`

```json
{ "data": { "id": 1, "email": "owner@example.com" } }
```

**Errors**

| Status | `code` | When |
|---|---|---|
| 400 | `malformed_request` | Body isn't valid JSON |
| 422 | `validation_failed` | See rules above (`required`, `email`, `min`/`max` on `password`, `eqfield` on `password_confirmation`) |
| 409 | `email_taken` | Email already registered (case-insensitive) |
| 500 | `password_hash_failed`, `register_failed`, `token_sign_failed` | Server failure |

### POST `/auth/login`

**Request** — `application/json`

| Field | Type | Rules |
|---|---|---|
| `email` | string | required, valid email. Trimmed + lowercased server-side |
| `password` | string | required |

```json
{ "email": "owner@example.com", "password": "secret123" }
```

**200 OK** + `Set-Cookie: access_token=...`

```json
{ "data": { "id": 1, "email": "owner@example.com" } }
```

**Errors**

| Status | `code` | When |
|---|---|---|
| 400 | `malformed_request` | Body isn't valid JSON |
| 422 | `validation_failed` | `email` missing/invalid, `password` missing |
| 401 | `invalid_credentials` | Unknown email **or** wrong password (same response for both) |
| 500 | `login_failed`, `token_sign_failed` | Server failure |

---

## 3. Profile (`/me`)

All routes: auth required. Operate on the caller only.

### Profile object

```json
{
  "id": 1,
  "name": "Budi",
  "email": "owner@example.com",
  "phone": "+6281234567890",
  "avatar_url": "/uploads/avatars/3f9c...e1.jpg",
  "address": "Jl. Sudirman 1, Jakarta",
  "latitude": -6.21,
  "longitude": 106.82
}
```

`avatar_url` is `null` when no avatar is set. `address`, `latitude` and
`longitude` are the user's location: all three are
set, or all three are `null` (a new account has no location). It's the only
location a user has: a walker's service area is a circle around it (see
`service_radius_km`, §4). Owners don't need one, since every booking carries
its own pickup point.

### GET `/me`

**200 OK** → `{ "data": <Profile> }`

| Status | `code` | When |
|---|---|---|
| 401 | `unauthenticated` | |
| 404 | `profile_not_found` | The token's user no longer exists |
| 500 | `profile_read_failed` | |

### PUT `/me`

Full replace of the editable fields. Email isn't editable here.

**Request** — `application/json`

| Field | Type | Rules |
|---|---|---|
| `name` | string | required, max 100 chars |
| `phone` | string | required, max 32 chars |
| `address` | string \| null | optional, non-empty, max 500 chars |
| `latitude` | number \| null | optional, −90 … 90 |
| `longitude` | number \| null | optional, −180 … 180 |

The location is all-or-nothing: send all three to set it, or omit/`null`
all three to clear it (full replace, so leaving them out clears a stored
location). Sending only some of them → `422 location_incomplete`. A caller
with a walker profile can't clear it → `409 location_required`; changing it
is fine (their service area moves with it).

```json
{
  "name": "Budi Santoso",
  "phone": "+6281234567890",
  "address": "Jl. Sudirman 1, Jakarta",
  "latitude": -6.21,
  "longitude": 106.82
}
```

**200 OK** → `{ "data": <Profile> }`

| Status | `code` | When |
|---|---|---|
| 400 | `malformed_request` | |
| 401 | `unauthenticated` | |
| 422 | `validation_failed` | `required` / `max` on `name`, `phone`; `min` / `max` on `address`, `latitude`, `longitude` |
| 422 | `location_incomplete` | Some but not all of `address`, `latitude`, `longitude` sent (no `details`) |
| 409 | `location_required` | Location cleared while the caller has a walker profile |
| 404 | `profile_not_found` | |
| 500 | `profile_update_failed` | |

### POST `/me/avatar`

Uploads or replaces the avatar; the previous file is deleted.

**Request** — `multipart/form-data`

| Part | Rules |
|---|---|
| `avatar` | required file; JPEG, PNG or WebP, detected from the bytes (filename and `Content-Type` are ignored); whole request body ≤ 5 MB |

**200 OK** → `{ "data": <Profile> }` with the new `avatar_url`.

| Status | `code` | When |
|---|---|---|
| 400 | `malformed_request` | Not a multipart body (message: `request body is not a valid multipart form`) |
| 401 | `unauthenticated` | |
| 422 | `avatar_required` | No `avatar` part |
| 422 | `avatar_too_large` | Request body over 5 MB (`avatar must be 5 MB or smaller`) |
| 422 | `avatar_empty` | File is 0 bytes |
| 422 | `avatar_unsupported_type` | Not JPEG/PNG/WebP |
| 404 | `profile_not_found` | |
| 500 | `avatar_read_failed`, `avatar_store_failed`, `avatar_update_failed` | |

These 422s have **no** `details`; the `code` itself identifies the problem.

### DELETE `/me/avatar`

Clears the avatar (idempotent — succeeds even when none is set).

**200 OK** → `{ "data": <Profile> }` with `"avatar_url": null`.

| Status | `code` | When |
|---|---|---|
| 401 | `unauthenticated` | |
| 404 | `profile_not_found` | |
| 500 | `avatar_update_failed` | |

---

## 4. Walker profile (`/me/walker-profile`)

All routes: auth required. Operate on the caller only.

A walker profile is optional and one-to-one with the user: nobody has one
after registering, and a user creates at most one. **Having one is what
makes a user a walker** (there are no account roles; the same account keeps
booking walks for its own dogs). It holds what [walker search](#6-walker-search)
scores walkers on, plus `accepting_bookings`, the walker's on/off switch.

A walker can only be booked while they have a walker profile **and**
`accepting_bookings` is `true`: `POST /bookings` returns `404
walker_not_found` for a walker without a profile and `409
walker_not_accepting_bookings` while the switch is off. Turning it off
doesn't touch bookings the walker already has, including pending ones still
waiting on their accept/reject.

The walker's name, phone, avatar and **location** stay on the profile
(`/me`); this resource only holds the walker-specific fields. A walker has
no separate location: the service area is a `service_radius_km` circle around
the user's own `latitude`/`longitude`. So a walker profile can only be
created once the user has set a location, and that location can't be
cleared while the walker profile exists.

### Walker profile object

```json
{
  "user_id": 1,
  "service_radius_km": 10,
  "accepted_sizes": ["small", "medium"],
  "accepted_energy_levels": ["low", "moderate", "high"],
  "handled_leash_behaviors": ["calm", "pulls"],
  "handled_temperaments": ["independent", "stubborn"],
  "accepted_age_groups": ["young", "adult"],
  "handles_reactive_dogs": false,
  "handles_escape_artists": true,
  "accepting_bookings": true,
  "created_at": "2026-10-28T10:00:00Z",
  "updated_at": "2026-10-28T10:00:00Z"
}
```

Each field corresponds to a dog field (§5). [Walker search](#6-walker-search)
only filters on the service area; every dog field is scored with partial
credit, so a walker who doesn't cover one is still listed, ranked lower.
`handled_temperaments` may be empty. `handles_reactive_dogs` /
`handles_escape_artists` only count when the dog is reactive / an escape
artist.

| Walker field | Dog field | Search use |
|---|---|---|
| `service_radius_km` (around the user's location from `/me`) | pickup point | Filter: pickup within the walker's radius (booking enforces it too) |
| `accepted_sizes` | `size` | Score, weight 3 |
| `handles_reactive_dogs` | `is_reactive` | Score, weight 3, only when the dog is reactive |
| `handles_escape_artists` | `is_escape_artist` | Score, weight 2, only when the dog is one |
| `accepted_energy_levels` | `energy_level` | Score, weight 2 |
| `handled_leash_behaviors` | `leash_behavior` | Score, weight 2 |
| `accepted_age_groups` | age group from `birth_date` | Score, weight 1 |
| `handled_temperaments` | `temperament` | Score, weight 1 |

The dog fields aren't booking rules: creating a booking doesn't re-check
them (the walker can still reject the booking). The service radius is.

### Walker profile request body (create and update)

Update is a **full replace** of these fields: send every one both times.
`accepting_bookings` isn't part of the body (if sent, it's ignored): a new
profile starts with `accepting_bookings: true`, `PUT /me/walker-profile`
leaves it as it is, and only
[`PUT /me/walker-profile/accepting-bookings`](#put-mewalker-profileaccepting-bookings)
changes it.

| Field | Type | Rules |
|---|---|---|
| `service_radius_km` | integer | required, 1 … 50 |
| `accepted_sizes` | string[] | required, ≥ 1 item, no duplicates, each one of `toy`, `small`, `medium`, `large`, `giant` |
| `accepted_energy_levels` | string[] | required, ≥ 1 item, no duplicates, each one of `low`, `moderate`, `high`, `very_high` |
| `handled_leash_behaviors` | string[] | required, ≥ 1 item, no duplicates, each one of `calm`, `pulls`, `lunges` |
| `handled_temperaments` | string[] | required (present, not `null`), `[]` allowed, no duplicates, each one of `independent`, `stubborn`, `aloof` |
| `accepted_age_groups` | string[] | required, ≥ 1 item, no duplicates, each one of `young`, `adult`, `senior` |
| `handles_reactive_dogs` | boolean | required (present, not `null`); `false` is valid |
| `handles_escape_artists` | boolean | required (present, not `null`); `false` is valid |

```json
{
  "service_radius_km": 10,
  "accepted_sizes": ["small", "medium"],
  "accepted_energy_levels": ["low", "moderate", "high"],
  "handled_leash_behaviors": ["calm", "pulls"],
  "handled_temperaments": ["independent", "stubborn"],
  "accepted_age_groups": ["young", "adult"],
  "handles_reactive_dogs": false,
  "handles_escape_artists": true
}
```

Validation codes per field: `required`, `min`/`max`
(`service_radius_km`), `min` with `param: "1"` (a list sent as
`[]` where at least one item is required), `unique` (a list with
duplicates), `oneof` (an unknown list item). A bad list item is reported
against the item's index, e.g.:

```json
{ "field": "accepted_sizes[1]", "code": "oneof", "param": "toy small medium large giant" }
```

### POST `/me/walker-profile`

Creates the caller's walker profile, with `accepting_bookings: true`.

**201 Created** → `{ "data": <WalkerProfile> }`

| Status | `code` | When |
|---|---|---|
| 400 | `malformed_request` | |
| 401 | `unauthenticated` | |
| 422 | `validation_failed` | |
| 409 | `walker_profile_exists` | The caller already has a walker profile; use `PUT` |
| 409 | `location_required` | The caller hasn't set a location in `PUT /me` yet |
| 500 | `walker_profile_create_failed` | |

### GET `/me/walker-profile`

**200 OK** → `{ "data": <WalkerProfile> }`

| Status | `code` | When |
|---|---|---|
| 401 | `unauthenticated` | |
| 404 | `walker_profile_not_found` | The caller hasn't created one yet |
| 500 | `walker_profile_read_failed` | |

### PUT `/me/walker-profile`

Full replace of the caller's walker profile, except `accepting_bookings`,
which keeps its current value (the response includes it).

**200 OK** → `{ "data": <WalkerProfile> }`

| Status | `code` | When |
|---|---|---|
| 400 | `malformed_request` | |
| 401 | `unauthenticated` | |
| 422 | `validation_failed` | Checked before the profile is looked up |
| 404 | `walker_profile_not_found` | The caller hasn't created one yet; use `POST` |
| 500 | `walker_profile_update_failed` | |

### PUT `/me/walker-profile/accepting-bookings`

Sets only the caller's `accepting_bookings` switch; every other walker
profile field is left as is.

```json
{ "accepting_bookings": false }
```

| Field | Type | Rules |
|---|---|---|
| `accepting_bookings` | boolean | required (present, not `null`); `false` is valid |

**200 OK** → only the switch and the profile's new `updated_at`, not the
full walker profile (the rest is unchanged, so the client already has it):

```json
{ "data": { "accepting_bookings": false, "updated_at": "2026-10-28T10:05:00Z" } }
```

| Status | `code` | When |
|---|---|---|
| 400 | `malformed_request` | |
| 401 | `unauthenticated` | |
| 422 | `validation_failed` | Checked before the profile is looked up |
| 404 | `walker_profile_not_found` | The caller hasn't created one yet |
| 500 | `walker_profile_update_failed` | |

### GET `/users/:id` — public profile

Anyone's public profile, for any signed-in caller (themselves included): the
walker preview page before booking. Contact details, location and the
walker's on/off switch are never included. Their rating comes from
[`GET /users/:id/reviews?as=walker`](#get-usersidreviews)'s `summary`.

**200 OK**

```json
{
  "data": {
    "id": 2,
    "name": "Budi",
    "avatar_url": "/uploads/avatars/9f3c.jpg",
    "walker": {
      "service_radius_km": 10,
      "accepted_sizes": ["small", "medium"],
      "accepted_energy_levels": ["low", "moderate", "high"],
      "handled_leash_behaviors": ["calm", "pulls"],
      "handled_temperaments": [],
      "accepted_age_groups": ["young", "adult"],
      "handles_reactive_dogs": false,
      "handles_escape_artists": true
    }
  }
}
```

`walker` holds the matchmaking fields of their [walker profile](#walker-profile-object)
while they can be booked, and is `null` otherwise: no walker profile, or
`accepting_bookings` switched off (the same rule booking create uses).

| Status | `code` | When |
|---|---|---|
| 401 | `unauthenticated` | |
| 404 | `user_not_found` | Unknown or non-integer id |
| 500 | `user_read_failed` | |

---

## 5. Dogs

All routes: auth required. A caller only ever sees their own,
non-deleted dogs — another owner's dog, a deleted dog, a missing id and a
non-integer id all return the same `404 dog_not_found`.

### Dog object

```json
{
  "id": 1,
  "name": "Mochi",
  "breed": "Shiba Inu",
  "sex": "female",
  "birth_date": "2023-04-15",
  "size": "small",
  "energy_level": "high",
  "leash_behavior": "pulls",
  "temperament": "stubborn",
  "is_reactive": false,
  "is_escape_artist": true,
  "avg_walk_time_minutes": 45,
  "feeding_permissions": "No treats, allergic to chicken",
  "special_needs": "",
  "vaccination_info": "Rabies 2026-01",
  "other_notes": "Has a collapsing trachea, use the harness",
  "avatar_url": null,
  "created_at": "2026-10-13T10:00:00Z",
  "updated_at": "2026-10-13T10:00:00Z"
}
```

The weighted fields (`size`, `energy_level`, `leash_behavior`, `temperament`,
`is_reactive`, `is_escape_artist`, plus the age group derived from
`birth_date`) feed walker matchmaking. The free-text fields are informational
only and shown to the walker. The age group is never stored or returned; it's
computed from `birth_date` when needed: `young` < 3 years, `adult` 3–7,
`senior` 8+.

### Dog request body (create and update)

Update is a **full replace** — send every field both times.

| Field | Type | Rules |
|---|---|---|
| `name` | string | required, max 100 chars |
| `breed` | string | required, max 100 chars |
| `sex` | string | required, one of `male`, `female` |
| `birth_date` | string | required, `YYYY-MM-DD`; not in the future (→ 422 `invalid_birth_date`) |
| `size` | string | required, one of `toy` (< 5 kg), `small` (5–10 kg), `medium` (10–25 kg), `large` (25–45 kg), `giant` (> 45 kg) |
| `energy_level` | string | required, one of `low`, `moderate`, `high`, `very_high` |
| `leash_behavior` | string | required, one of `calm`, `pulls`, `lunges` |
| `temperament` | string | required, one of `independent`, `stubborn`, `aloof` |
| `is_reactive` | boolean | required (present, not `null`) — `false` is valid |
| `is_escape_artist` | boolean | required (present, not `null`) — `false` is valid |
| `avg_walk_time_minutes` | integer | required, 1–180. Becomes a booking's `duration_minutes` |
| `feeding_permissions` | string | required (present, not `null`), max 2000 chars — `""` allowed |
| `special_needs` | string | required (present, not `null`), max 2000 chars — `""` allowed |
| `vaccination_info` | string | required (present, not `null`), max 2000 chars — `""` allowed |
| `other_notes` | string | required (present, not `null`), max 2000 chars — `""` allowed |

```json
{
  "name": "Mochi",
  "breed": "Shiba Inu",
  "sex": "female",
  "birth_date": "2023-04-15",
  "size": "small",
  "energy_level": "high",
  "leash_behavior": "pulls",
  "temperament": "stubborn",
  "is_reactive": false,
  "is_escape_artist": true,
  "avg_walk_time_minutes": 45,
  "feeding_permissions": "No treats, allergic to chicken",
  "special_needs": "",
  "vaccination_info": "Rabies 2026-01",
  "other_notes": "Has a collapsing trachea, use the harness"
}
```

Validation codes per field: `required`, `max` (`name`, `breed`, text
fields), `oneof` with the allowed values as `param` (e.g. `"male female"`),
`datetime` with `param: "2006-01-02"` (`birth_date` not a valid
`YYYY-MM-DD` date), `gt` with `param: "0"` (`avg_walk_time_minutes`).

### POST `/dogs`

**201 Created** → `{ "data": <Dog> }`

| Status | `code` | When |
|---|---|---|
| 400 | `malformed_request` | |
| 401 | `unauthenticated` | |
| 422 | `validation_failed` | |
| 422 | `invalid_birth_date` | `birth_date` is in the future (no `details`) |
| 500 | `dog_create_failed` | |

### GET `/dogs`

**200 OK** → `{ "data": [<Dog>, ...] }`, ordered by `id` ascending. Empty list
is `[]`, never `null`.

| Status | `code` | When |
|---|---|---|
| 401 | `unauthenticated` | |
| 500 | `dog_list_failed` | |

### GET `/dogs/:id`

**200 OK** → `{ "data": <Dog> }`

| Status | `code` | When |
|---|---|---|
| 401 | `unauthenticated` | |
| 404 | `dog_not_found` | |
| 500 | `dog_read_failed` | |

### PUT `/dogs/:id`

**200 OK** → `{ "data": <Dog> }`

| Status | `code` | When |
|---|---|---|
| 400 | `malformed_request` | |
| 401 | `unauthenticated` | |
| 404 | `dog_not_found` | Checked before the body, so a bad id returns 404 even with an invalid body |
| 422 | `validation_failed` | |
| 422 | `invalid_birth_date` | `birth_date` is in the future (no `details`) |
| 500 | `dog_update_failed` | |

### DELETE `/dogs/:id`

Soft delete; the dog disappears from `/dogs` but past bookings still
reference it.

**204 No Content** (no body)

| Status | `code` | When |
|---|---|---|
| 401 | `unauthenticated` | |
| 404 | `dog_not_found` | Including a dog already deleted |
| 500 | `dog_delete_failed` | |

### POST `/dogs/:id/avatar`

Same upload rules and error codes as `POST /me/avatar` (`avatar` part,
≤ 5 MB, JPEG/PNG/WebP), with `dog_not_found` in place of
`profile_not_found`. The image is validated before the dog lookup, so a
bad image on a missing dog reports the image error.

**200 OK** → `{ "data": <Dog> }`

### DELETE `/dogs/:id/avatar`

**200 OK** → `{ "data": <Dog> }` with `"avatar_url": null` (idempotent).

| Status | `code` | When |
|---|---|---|
| 401 | `unauthenticated` | |
| 404 | `dog_not_found` | |
| 500 | `avatar_update_failed` | |

---

## 6. Walker search

### GET `/walkers`

The matchmaking list (ST02): the walkers who fit one of the caller's dogs
best, for a walk from a pickup point at a time. Auth required.

A walker is listed when all of these hold:
- they have a [walker profile](#4-walker-profile-mewalker-profile) with
  `accepting_bookings` on, and aren't the caller;
- the pickup point is within their `service_radius_km` of their location
  (the same rule `POST /bookings` enforces);
- no live booking holds them during the dog's walk
  (`scheduled_at` + the dog's `avg_walk_time_minutes`), the same check that
  makes `POST /bookings` return `walker_unavailable`.

Nothing about the dog filters walkers out. The 500 nearest walkers who pass
are scored on how well their profile covers the dog (weights in
[§4](#4-walker-profile-mewalker-profile)), and the 20 best come back:
highest `match_score` first, then nearest. In a dense area, walkers past
the nearest 500 aren't considered.

**Query**

| Param | Type | Rules |
|---|---|---|
| `dog_id` | integer | required, > 0; must be the caller's active dog |
| `lat` | number | required, −90 … 90 |
| `lng` | number | required, −180 … 180 |
| `scheduled_at` | string | required, RFC 3339 (bad format → 400); same grid/range rules as [`POST /bookings`](#post-bookings) (→ 422 `invalid_schedule`). URL-encode a `+hh:mm` offset as `%2B` |

```
GET /api/v1/walkers?dog_id=3&lat=-6.2297&lng=106.8295&scheduled_at=2026-11-10T03:00:00Z
```

**200 OK**

```json
{
  "data": [
    {
      "id": 1,
      "name": "Ana Wijaya",
      "avatar_url": null,
      "distance_km": 2.3,
      "match_score": 100,
      "mismatches": []
    },
    {
      "id": 6,
      "name": "Fajar Nugroho",
      "avatar_url": "/uploads/avatars/9f3c.jpg",
      "distance_km": 2.8,
      "match_score": 89,
      "mismatches": ["temperament"]
    }
  ]
}
```

- `distance_km` — walker's location to the pickup point, rounded to 0.1 km.
- `match_score` — 0 … 100: the share of the applicable weight the walker
  covers, rounded.
- `mismatches` — the dog fields the walker doesn't cover, from `size`,
  `is_reactive`, `is_escape_artist`, `energy_level`, `leash_behavior`,
  `age_group`, `temperament`, in that order; `[]` for a full match.
- `data` is `[]` when nobody qualifies.

**Errors**

| Status | `code` | When |
|---|---|---|
| 401 | `unauthenticated` | |
| 400 | `malformed_request` | Non-numeric `dog_id`/`lat`/`lng`, non-RFC 3339 `scheduled_at` |
| 422 | `validation_failed` | Query rules above (has `details`) |
| 422 | `invalid_schedule` | Same messages as `POST /bookings` (no `details`) |
| 404 | `dog_not_found` | Dog isn't the caller's, or was deleted |
| 500 | `dog_read_failed`, `walker_search_failed`, `walker_availability_failed` | |

## 7. Bookings

### Lifecycle

```mermaid
stateDiagram-v2
    [*] --> awaiting_payment: POST /bookings
    awaiting_payment --> pending: payment webhook
    awaiting_payment --> payment_expired: unpaid 30 min (+2 min grace)
    awaiting_payment --> cancelled: owner cancels
    pending --> confirmed: walker accepts
    pending --> rejected: walker rejects (refunded)
    pending --> expired: unanswered 20 min (refunded)
    pending --> cancelled: owner cancels (refunded)
    confirmed --> in_progress: walker starts (start code)
    confirmed --> cancelled: either side cancels, or no-show
    in_progress --> completed: walker ends, or auto-end
```

Time limits are enforced both by the endpoints and by a worker that runs
every minute, so a booking moves on even if nobody calls the API. Times use
**T** = `scheduled_at`, **d** = `duration_minutes`, **R** = `owner_missing_at`
(walker tapped "I'm here, owner isn't"), **S** = `started_at`.

| Rule | Value |
|---|---|
| Price | flat Rp 50.000 (`total_price: 50000`) |
| `scheduled_at` grid | on `:00` or `:30` |
| `scheduled_at` range | ≥ 60 min from now, ≤ 7 days from now |
| Walker ↔ pickup distance | within the walker's `service_radius_km` (≤ 50 km) |
| Walk length | dog's `avg_walk_time_minutes`, snapshotted as `duration_minutes` |
| Payment window | 30 min from creation (`payment_deadline_at`), plus 2 min grace for a late webhook |
| Walker acceptance window | 20 min from payment (`acceptance_deadline_at`) |
| Owner free cancellation | until T − 2 h; then 50% back (`free_cancellation_until`, `late_cancellation_refund`) |
| Start opens | T − 15 min |
| Late | not started by `late_at` = min(T + 15 min, T + d) → `is_late: true`, owner can cancel for 100% |
| "I'm here, owner isn't" | walker can report from T until `late_at`; owner must hand over the code by `owner_deadline_at` = min(R + 15 min, T + d) |
| Walker no-show | not started by T + d → cancelled by the system, owner refunded 100% |
| Owner no-show | reported and not started by `owner_deadline_at` → cancelled by the system, owner refunded 100%, walker earns nothing |
| Start-code tries | 5 wrong codes per booking → `/start` refuses for good (`start_code_locked`); the walk ends like any unstarted one |
| Ended early | walked < 80% of d → `ended_early: true`, `early_end_reason` required |
| End reminder | still in progress at S + d + 15 min → walker reminded once |
| Auto-end | still in progress at S + 2d → completed by the system (`ended_by: "system"`, no photo) |
| Late penalty | a late walk that's completed refunds 20% of the walker's earning to the owner (`refund_amount`) |

### Visibility

An account can be owner on one booking and walker on another; the side is
decided per booking by `owner_id` / `walker_id`, never by the account.

- As **owner**, the caller sees every booking they created, any status.
- As **walker**, the caller sees only bookings sent to them **that have been
  paid** (`paid_at` not null). An unpaid/expired-unpaid booking is invisible
  to the walker and returns `404 booking_not_found`.
- `GET /bookings`, `GET /bookings/past` and `GET /bookings/:id` show both sides. Pay only finds
  bookings where the caller is the owner; accept, reject, start, owner-missing
  and end only those where they're the (paid) walker; cancel works for either
  side. Anything else is `404 booking_not_found`.
- Someone else's booking, a missing id and a non-integer id all return
  `404 booking_not_found`.

### Booking object

```json
{
  "id": 1,
  "code": "DOREMIFA",
  "status": "confirmed",
  "owner_id": 1,
  "walker_id": 2,
  "dog_id": 1,
  "scheduled_at": "2026-10-14T07:00:00Z",
  "duration_minutes": 60,
  "address": "Jl. Sudirman 1",
  "latitude": -6.21,
  "longitude": 106.82,
  "instructions": null,
  "total_price": 50000,
  "requested_at": "2026-10-13T10:00:00Z",
  "payment_deadline_at": "2026-10-13T10:30:00Z",
  "paid_at": "2026-10-13T10:05:00Z",
  "acceptance_deadline_at": "2026-10-13T10:25:00Z",
  "responded_at": "2026-10-13T10:12:00Z",
  "start_code": "481930",
  "start_attempts_left": null,
  "owner_missing_at": null,
  "owner_deadline_at": null,
  "late_at": "2026-10-14T07:15:00Z",
  "started_at": null,
  "ended_at": null,
  "ended_by": null,
  "end_photo_url": null,
  "early_end_reason": null,
  "ended_early": false,
  "cancelled_at": null,
  "cancellation_reason": null,
  "cancelled_by": null,
  "refund_amount": null,
  "free_cancellation_until": "2026-10-14T05:00:00Z",
  "late_cancellation_refund": 25000,
  "is_late": false,
  "owner_reviewed_at": null,
  "walker_reviewed_at": null,
  "created_at": "2026-10-13T10:00:00Z",
  "updated_at": "2026-10-13T10:12:00Z"
}
```

| Field | Notes |
|---|---|
| `code` | 8 uppercase letters, human-facing booking reference |
| `status` | `awaiting_payment`, `pending`, `confirmed`, `in_progress`, `completed`, `payment_expired`, `rejected`, `expired`, `cancelled` |
| `paid_at`, `acceptance_deadline_at` | set when the payment webhook confirms |
| `responded_at` | set on accept/reject |
| `start_code` | 6 digits, set on accept. **Only shown to the owner** — always `null` in the walker's view |
| `start_attempts_left` | **Walker's view only** (`null` for the owner): wrong start codes left before `/start` refuses for good (5, down to 0) |
| `owner_missing_at` | when the walker reported the owner missing; `null` if they didn't |
| `owner_deadline_at` | while `confirmed` and reported: when the owner must have handed over the code by. `null` otherwise |
| `late_at` | while `confirmed`, not late and not reported: when the walk becomes late (and reporting closes). `null` otherwise |
| `started_at`, `ended_at` | set on start / end (or auto-end) |
| `ended_by` | `"walker"` or `"system"` (auto-ended); `null` until completed |
| `end_photo_url` | the walker's end-of-walk photo, relative to the API host (`/uploads/walk-photos/…`); `null` if auto-ended |
| `early_end_reason`, `ended_early` | `ended_early` is derived: the walk ran under 80% of `duration_minutes`. The reason is only kept then |
| `cancelled_at`, `cancellation_reason` | set on cancel |
| `cancelled_by` | `"pet-owner"`, `"walker"`, or `"system"` (no-show; `owner_missing_at` set means it was the owner's) |
| `refund_amount` | whole rupiah back to the owner: on a cancel, or a late walk's penalty on completion. `null` if nothing was refunded. Set as soon as the refund is decided; the worker sends it to the provider a few seconds later and retries for up to ~5 h if it fails, so a provider outage never fails the request |
| `free_cancellation_until`, `late_cancellation_refund` | **Owner's view of a `confirmed`, not-late booking only**: a full refund before `free_cancellation_until`, `late_cancellation_refund` after. `null` otherwise (a pending or late booking always refunds in full) |
| `is_late` | the walker hadn't started by `late_at`. Stays `true` once set |
| `owner_reviewed_at`, `walker_reviewed_at` | set when that side submits its post-walk review. A `completed` booking with the caller's side still `null` is what `409 pending_review` is about |
| Every nullable field | always present in the JSON, `null` when unset |

### POST `/bookings`

Holds the walker's slot as `awaiting_payment` and opens the checkout. Any
account can book (it's the owner of the new booking), for one of its own
dogs. The walker is any other user with a walker profile that's accepting
bookings.

**Request** — `application/json`

| Field | Type | Rules |
|---|---|---|
| `walker_id` | integer | required, > 0 |
| `dog_id` | integer | required, > 0; must be the caller's active dog |
| `scheduled_at` | string | required, RFC 3339 (bad format → 400); grid/range rules above (→ 422 `invalid_schedule`) |
| `address` | string | required, max 500 chars |
| `latitude` | number | required (present, not `null`), −90 … 90 |
| `longitude` | number | required (present, not `null`), −180 … 180 |
| `instructions` | string \| null | optional, max 2000 chars |

```json
{
  "walker_id": 2,
  "dog_id": 1,
  "scheduled_at": "2026-10-14T09:00:00Z",
  "address": "Jl. Sudirman 1",
  "latitude": -6.21,
  "longitude": 106.82,
  "instructions": "Ring the bell twice"
}
```

**201 Created**

```json
{
  "data": {
    "checkout_url": "http://localhost:4000/checkout/cs_mqLYJf_OxyIDMYuN",
    "booking": <Booking, status "awaiting_payment">
  }
}
```

Redirect the owner to `checkout_url`. If opening the checkout failed,
`checkout_url` is `null` but the booking still exists and holds the slot —
offer "Retry payment" (`POST /bookings/:id/pay`).

After paying, the provider redirects to
`<FRONTEND_URL>/bookings/<id>/payment?result=success` (or `?result=cancel`).
**That redirect is not proof of payment** — poll `GET /bookings/:id` until
`status` becomes `pending`.

**Errors** (in the order they're checked)

| Status | `code` | When |
|---|---|---|
| 401 | `unauthenticated` | |
| 400 | `malformed_request` | Bad JSON, wrong types, non-RFC 3339 `scheduled_at` |
| 422 | `validation_failed` | Field rules above |
| 422 | `self_booking` | `walker_id` is the caller's own id (no `details`) |
| 422 | `invalid_schedule` | Message is one of: `scheduled_at must be on a 30-minute boundary`, `scheduled_at must be at least 60 minutes from now`, `scheduled_at must be within 7 days from now` (no `details`) |
| 409 | `pending_review` | Caller has a `completed` booking with `owner_reviewed_at` still `null` |
| 404 | `dog_not_found` | Dog isn't the caller's, or was deleted |
| 404 | `walker_not_found` | No such user, or they have no walker profile or no location set |
| 409 | `walker_not_accepting_bookings` | Walker has `accepting_bookings` off |
| 409 | `walker_out_of_range` | Pickup point is outside the walker's `service_radius_km` |
| 409 | `walker_unavailable` | Walker already has an overlapping held/confirmed booking |
| 409 | `dog_already_booked` | This dog already has an overlapping booking |
| 409 | `too_many_waiting_bookings` | Owner already has 5 unexpired `awaiting_payment` / `pending` bookings |
| 500 | `booking_create_failed`, `dog_read_failed`, `review_check_failed` | |

### GET `/bookings`

The caller's **active** bookings, from both sides in one list: the ones they
made as owner, plus the paid ones sent to them as walker (visibility rules
above). Active means either:

- not finished yet: `awaiting_payment`, `pending`, `confirmed`, `in_progress`; or
- `completed` but not yet reviewed **from the caller's side** of it
  (`owner_reviewed_at` / `walker_reviewed_at` is `null`).

Everything else is in [`GET /bookings/past`](#get-bookingspast). There are only
ever a few active bookings (the review gate blocks new ones while reviews are
due), so the list isn't paged. It's unordered; clients sort per section. The
caller's role plays no part. Tell the sides apart by comparing `owner_id` /
`walker_id` with the caller's id (`GET /me`).

**200 OK** → `{ "data": [<Booking list item>, ...] }` (`[]` when empty)

A list item is the [Booking object](#booking-object) plus who and what it's
for, so a list renders without a request per booking. Each item is shown from
the caller's side of it: `start_code` is filled in only where the caller is the
owner, and stays `null` where they're the walker.

```json
{
  "id": 1,
  "...": "every Booking field",
  "owner":  { "id": 1, "name": "Ana", "avatar_url": null },
  "walker": { "id": 2, "name": "Budi", "avatar_url": "/uploads/avatars/9f3c.jpg" },
  "dog":    { "id": 1, "name": "Mochi", "breed": "Toy Poodle", "avatar_url": null }
}
```

`dog` is still filled in after the dog is deleted. These three objects are
on list items and `GET /bookings/:id`, not on the action responses.

| Status | `code` | When |
|---|---|---|
| 401 | `unauthenticated` | |
| 500 | `booking_list_failed` | |

### GET `/bookings/past`

The caller's bookings that aren't [active](#get-bookings), from both sides,
latest walk first (`scheduled_at` desc, then `id` desc), a page at a time.

**Query**

| Param | Rules |
|---|---|
| `limit` | optional, 1–50; omitted or `0` means 20 |
| `before` | optional, the previous page's `next_cursor`, passed back untouched |

**200 OK**

```json
{
  "data": {
    "bookings": [<Booking list item>, ...],
    "next_cursor": "MjAyNi0xMS0xMFQxMDowMDowMFp8NDI"
  }
}
```

`bookings` is `[]` when empty. `next_cursor` is `null` on the last page.
Otherwise it's an opaque, URL-safe string: don't parse it or build one.

| Status | `code` | When |
|---|---|---|
| 400 | `invalid_cursor` | `before` isn't a `next_cursor` this API returned |
| 400 | `malformed_request` | Non-integer `limit` |
| 401 | `unauthenticated` | |
| 422 | `validation_failed` | `limit` out of range |
| 500 | `booking_list_failed` | |

### GET `/bookings/:id`

A booking the caller is on either side of (visibility rules above), shown
from their side: `start_code` only appears when they're the owner.

**200 OK** → `{ "data": <Booking list item> }`: the same shape as a
[`GET /bookings`](#get-bookings) item, with `owner`, `walker` and `dog`.

| Status | `code` | When |
|---|---|---|
| 401 | `unauthenticated` | |
| 404 | `booking_not_found` | |
| 500 | `booking_read_failed` | |

### POST `/bookings/:id/pay` — the booking's owner

Returns the checkout URL for an unpaid booking — the same URL while the
checkout is open ("continue payment"), a new one otherwise. Does **not**
change the booking. No request body.

**200 OK**

```json
{
  "data": {
    "checkout_url": "http://localhost:4000/checkout/cs_mqLYJf_OxyIDMYuN",
    "booking": <Booking, status "awaiting_payment">
  }
}
```

Unlike create, `checkout_url` is never `null` here.

| Status | `code` | When |
|---|---|---|
| 401 | `unauthenticated` | |
| 404 | `booking_not_found` | |
| 409 | `booking_not_payable` | Status isn't `awaiting_payment` |
| 409 | `payment_window_expired` | Past `payment_deadline_at` |
| 409 | `payment_already_made` | Paid, but the confirmation webhook hasn't landed yet — poll the booking |
| 500 | `booking_pay_failed`, `payment_read_failed`, `checkout_create_failed`, `payment_record_failed` | |

### POST `/bookings/:id/cancel` — either side

Who's cancelling comes from the booking's `owner_id` / `walker_id`. Optional
JSON body; an empty body is fine.

| Field | Type | Rules |
|---|---|---|
| `reason` | string \| null | max 500 chars. Optional for the owner, **required for the walker** |

| Caller | Allowed from | Refund to owner | Walker earns |
|---|---|---|---|
| Owner | `awaiting_payment` | nothing was paid; checkout is closed | – |
| Owner | `pending` | 100% | – |
| Owner | `confirmed`, before T − 2 h | 100% | – |
| Owner | `confirmed`, from T − 2 h (not late) | 50% (`late_cancellation_refund`) | the rest, less the platform fee |
| Owner | `confirmed`, late (`is_late` or past `late_at`) | 100% | – |
| Walker | `confirmed` only (reject a `pending` one instead) | 100% | – |

**200 OK** → `{ "data": <Booking, status "cancelled", cancelled_at, cancelled_by and refund_amount set> }`

| Status | `code` | When |
|---|---|---|
| 401 | `unauthenticated` | |
| 400 | `malformed_request` | Bad JSON |
| 422 | `validation_failed` | `reason` over 500 chars |
| 404 | `booking_not_found` | |
| 409 | `booking_not_cancellable` | Owner: status isn't `awaiting_payment` / `pending` / `confirmed`. Walker: status isn't `confirmed` |
| 409 | `cancellation_reason_required` | Walker sent no (or a blank) `reason` |
| 500 | `booking_cancel_failed`, `payment_read_failed`, `checkout_expire_failed`, `refund_failed`, `refund_record_failed`, `earning_record_failed` | |

### POST `/bookings/:id/accept` — the booking's walker

Confirms a paid booking and issues the owner's `start_code`. No request body.
Works even while the walker's `accepting_bookings` is off: that switch only
stops new bookings.

**200 OK** → `{ "data": <Booking, status "confirmed", responded_at set, start_code null> }`

(The walker's view always hides `start_code`; the owner sees it.)

| Status | `code` | When |
|---|---|---|
| 401 | `unauthenticated` | |
| 409 | `pending_review` | Walker has a `completed` booking with `walker_reviewed_at` still `null` |
| 404 | `booking_not_found` | Caller isn't its walker, or it's not paid |
| 409 | `booking_not_pending` | Status isn't `pending` |
| 409 | `acceptance_window_expired` | Past `acceptance_deadline_at` |
| 500 | `booking_accept_failed`, `review_check_failed` | |

### POST `/bookings/:id/reject` — the booking's walker

Declines a paid booking; the owner is refunded. No request body.

**200 OK** → `{ "data": <Booking, status "rejected", responded_at set> }`

| Status | `code` | When |
|---|---|---|
| 401 | `unauthenticated` | |
| 404 | `booking_not_found` | |
| 409 | `booking_not_pending` | |
| 409 | `acceptance_window_expired` | |
| 500 | `booking_reject_failed`, `refund_failed`, `refund_record_failed` | |

### POST `/bookings/:id/start` — the booking's walker

The walker enters the start code the owner hands over at pickup (ST06); the
walk moves to `in_progress`. Opens at T − 15 min and closes at T + d, or at
`owner_deadline_at` if the walker reported the owner missing. Starting after
`late_at` (without a report) sets `is_late: true`. A wrong code is counted
(`start_attempts_left` goes down); after 5, the walk can't be started, even with
the right code, and is cancelled when the window closes.

**Request** — `application/json`

| Field | Type | Rules |
|---|---|---|
| `start_code` | string | required, exactly 6 digits |

**200 OK** → `{ "data": <Booking, status "in_progress", started_at set> }`

| Status | `code` | When (in the order they're checked) |
|---|---|---|
| 401 | `unauthenticated` | |
| 400 | `malformed_request` | Bad JSON |
| 422 | `validation_failed` | `start_code` missing or not 6 digits |
| 404 | `booking_not_found` | |
| 409 | `booking_not_startable` | Status isn't `confirmed` (already started, cancelled, …) |
| 409 | `too_early_to_start` | Before T − 15 min |
| 409 | `start_window_closed` | At or after T + d, or `owner_deadline_at` once reported |
| 409 | `start_code_locked` | 5 wrong codes already entered |
| 409 | `invalid_start_code` | Code doesn't match (counts as a try) |
| 500 | `booking_start_failed` | |

### POST `/bookings/:id/owner-missing` — the booking's walker

"I'm here, owner isn't": the walker is at pickup and the owner hasn't handed
over the start code. No request body. Allowed from T until the walk would be
late (`late_at`). From then on:

- the walk can't become late (`late_at` turns `null`, `is_late` stays `false`);
- the owner is notified and must hand over the code by `owner_deadline_at` =
  min(R + 15 min, T + d);
- if it's still not started by then, the system cancels it as an owner
  no-show (`cancelled_by: "system"`, owner refunded in full, walker earns
  nothing - the report is only their word, so it can't be what pays them).

Reporting again changes nothing and returns the booking as it is.

**200 OK** → `{ "data": <Booking, owner_missing_at and owner_deadline_at set> }`

| Status | `code` | When (in the order they're checked) |
|---|---|---|
| 401 | `unauthenticated` | |
| 404 | `booking_not_found` | |
| 409 | `booking_not_startable` | Status isn't `confirmed` |
| 409 | `too_early_to_report` | Before T |
| 409 | `report_window_closed` | The walk is already late (`is_late`, or past `late_at`) |
| 500 | `owner_missing_report_failed` | |

### POST `/bookings/:id/end` — the booking's walker

Finishes a walk in progress (ST07) with a photo taken at the end; it moves to
`completed` and the walker's earning is recorded (see [Earnings](#8-earnings)).
No minimum length and no owner approval: a walk that ran under 80% of
`duration_minutes` comes back `ended_early: true` and needs a reason. If the
walk was late, 20% of the walker's earning is refunded to the owner and shown
as `refund_amount`.

**Request** — `multipart/form-data`, whole body ≤ 5 MB

| Field | Type | Rules |
|---|---|---|
| `photo` | file | required; JPEG, PNG or WebP, detected from the bytes |
| `early_end_reason` | string | max 500 chars. Required when the walk ended early; ignored (dropped) otherwise |

**200 OK** → `{ "data": <Booking, status "completed", ended_at, ended_by "walker" and end_photo_url set> }`

| Status | `code` | When (in the order they're checked) |
|---|---|---|
| 401 | `unauthenticated` | |
| 422 | `photo_too_large` | Body over 5 MB |
| 422 | `photo_required` | No `photo` part |
| 400 | `malformed_request` | Not a valid multipart form |
| 422 | `validation_failed` | `early_end_reason` over 500 chars |
| 422 | `photo_empty`, `photo_unsupported_type` | Empty file, or not JPEG/PNG/WebP |
| 404 | `booking_not_found` | |
| 409 | `booking_not_endable` | Status isn't `in_progress` (incl. already auto-ended) |
| 409 | `early_end_reason_required` | Ended early without a reason |
| 500 | `booking_end_failed`, `photo_read_failed`, `photo_store_failed`, `earning_record_failed`, `refund_failed`, `refund_record_failed` | |

---

## 8. Earnings

### GET `/earnings`

The caller's walker earnings ledger: one entry per booking that paid them,
newest first (`id` desc), a page at a time, plus totals over the whole ledger.
Any account can call it; one that never walked gets an empty list. It's a
ledger, not a payout — the money stays with the platform until payouts exist.
Amounts are whole rupiah.

**Query**

| Param | Rules |
|---|---|
| `limit` | optional, 1–50; omitted or `0` means 20 |
| `before` | optional, the previous page's `next_cursor` |

**200 OK**

```json
{
  "data": {
    "total_amount": 36000,
    "earning_count": 1,
    "platform_fee_percent": 10,
    "late_penalty_percent": 20,
    "earnings": [
      {
        "id": 3,
        "booking_id": 12,
        "booking_code": "QWERTYUI",
        "scheduled_at": "2026-10-14T07:00:00Z",
        "dog_name": "Mochi",
        "owner_name": "Ana",
        "kind": "walk",
        "gross_amount": 50000,
        "fee_amount": 5000,
        "penalty_amount": 9000,
        "amount": 36000,
        "created_at": "2026-10-14T08:05:00Z"
      }
    ],
    "next_cursor": null
  }
}
```

| Field | Notes |
|---|---|
| `total_amount`, `earning_count` | the sum of `amount` and the number of entries over the **whole** ledger, the same on every page |
| `next_cursor` | `null` on the last page; otherwise pass it as `before` to get the next page |
| `kind` | `walk` (a completed walk, early or auto-ended included), `late_cancellation` (the owner cancelled inside the 50% window), `owner_no_show` (no longer recorded - owner no-shows are a full refund now; past rows keep it) |
| `gross_amount` | what the platform kept for the booking: the price, or the price minus the owner's refund |
| `fee_amount` | the platform's fee, `platform_fee_percent` of gross, rounded down |
| `penalty_amount` | a late walk's penalty, `late_penalty_percent` of (gross − fee), refunded to the owner; `0` otherwise |
| `amount` | what the walker earned: `gross_amount − fee_amount − penalty_amount` |
| `platform_fee_percent`, `late_penalty_percent` | the rates new earnings are charged; each entry keeps the amounts it was actually charged |

A walker who cancels, or whose walk is cancelled as a walker no-show, earns
nothing, so no entry is created.

| Status | `code` | When |
|---|---|---|
| 400 | `malformed_request` | Non-integer `limit`/`before` |
| 401 | `unauthenticated` | |
| 422 | `validation_failed` | `limit` out of range, `before` ≤ 0 |
| 500 | `earnings_read_failed` | |

---


## 9. Reviews

Post-walk reviews are mandatory (ST11, ST12). Once a booking is `completed`,
the owner reviews the walker, and the walker reviews the owner **and the dog**
in one submission. Until a side has reviewed, that user gets
`409 pending_review` on booking create (owner) or accept (walker). This
applies to every completed booking they haven't reviewed, not just the
latest one. Submitting sets the booking's `owner_reviewed_at` /
`walker_reviewed_at`.

### Review object

```json
{
  "id": 1,
  "booking_id": 12,
  "reviewer_id": 1,
  "reviewee_id": 2,
  "reviewee_role": "walker",
  "rating": 5,
  "comment": "Great walk",
  "created_at": "2026-10-14T10:00:00Z"
}
```

`reviewee_role` is the side of the booking the reviewee was on: `walker`
(written by the owner) or `pet-owner` (written by the walker). An account can
act as both, so this, not the account's role, separates its walker reviews
from its owner reviews.

### Dog review object

```json
{
  "id": 1,
  "booking_id": 12,
  "reviewer_id": 2,
  "dog_id": 1,
  "rating": 5,
  "comment": null,
  "created_at": "2026-10-14T10:05:00Z"
}
```

`rating` is 1–5. A `comment` is trimmed, and a blank one is stored as `null`.

### POST `/bookings/:id/reviews`

Either party of a `completed` booking. The server works out the caller's side
from the booking.

**Request (owner)**

```json
{ "rating": 5, "comment": "Great walk" }
```

**Request (walker)**: `dog` is required.

```json
{
  "rating": 4,
  "comment": "Owner was on time",
  "dog": { "rating": 5, "comment": "Very calm" }
}
```

| Field | Type | Rules |
|---|---|---|
| `rating` | int | required, 1–5 |
| `comment` | string | optional, ≤ 1000 chars |
| `dog` | object | walker: required; owner: must be absent |
| `dog.rating` | int | required, 1–5 |
| `dog.comment` | string | optional, ≤ 1000 chars |

**201 Created**

```json
{
  "data": {
    "review": <Review>,
    "dog_review": <Dog review> // null for the owner
  }
}
```

The walker's two reviews are written together, or neither is.

| Status | `code` | When |
|---|---|---|
| 400 | `malformed_request` | |
| 401 | `unauthenticated` | |
| 404 | `booking_not_found` | Not a party to it, or non-integer id |
| 422 | `validation_failed` | Field rules above (nested fields as `dog.rating`) |
| 409 | `booking_not_completed` | Status isn't `completed` |
| 409 | `review_already_submitted` | Caller's side already reviewed this booking (checked before `dog`) |
| 409 | `dog_review_required` | Walker sent no `dog` |
| 409 | `dog_review_not_allowed` | Owner sent `dog` |
| 500 | `review_create_failed` | |

### GET `/users/:id/reviews`

Reviews a user received in one role, newest first. Any signed-in caller.
Since an account can be both a walker and an owner, the role is required and
the two are never mixed, in the list or in the summary:

- `?as=walker`: reviews from owners about their walking (the walker preview page).
- `?as=pet-owner`: reviews from walkers about them as an owner (a walker
  weighing an incoming request).

**Query**

| Param | Rules |
|---|---|
| `as` | required, `walker` or `pet-owner` |
| `limit` | optional, 1–50; omitted or `0` means 20 |
| `before` | optional, the previous page's `next_cursor` |

**200 OK**

```json
{
  "data": {
    "summary": { "average_rating": 4.6, "review_count": 37 },
    "reviews": [
      {
        "id": 91,
        "booking_id": 12,
        "reviewee_id": 2,
        "reviewee_role": "walker",
        "rating": 5,
        "comment": "Great walk",
        "reviewer": { "id": 3, "name": "Ana", "avatar_url": null },
        "created_at": "2026-10-14T10:00:00Z"
      }
    ],
    "next_cursor": 74
  }
}
```

- `summary` covers every review the user has in that role, not just this page.
  `average_rating` is rounded to one decimal, and is `null` when
  `review_count` is 0.
- `reviews` is `[]` when there are none. `next_cursor` is `null` on the last
  page; otherwise pass it as `before` to get the next page.

| Status | `code` | When |
|---|---|---|
| 400 | `malformed_request` | Non-integer `limit`/`before` |
| 401 | `unauthenticated` | |
| 404 | `user_not_found` | |
| 422 | `validation_failed` | `as` missing or not `walker`/`pet-owner`, `limit` out of range, `before` ≤ 0 |
| 500 | `review_list_failed` | |

### GET `/dogs/:id/reviews`

A dog's reviews from walkers, newest first, for weighing an incoming
request. Any signed-in caller. A deleted dog's reviews are still listed.
Paging (`limit`, `before`) and `summary` work the same as
`GET /users/:id/reviews`; there's no `as`. Each item has `dog_id` in place of
`reviewee_id` and `reviewee_role`.

| Status | `code` | When |
|---|---|---|
| 400 | `malformed_request` | Non-integer `limit`/`before` |
| 401 | `unauthenticated` | |
| 404 | `dog_not_found` | |
| 422 | `validation_failed` | |
| 500 | `review_list_failed` | |

---

## 10. Chat

One thread per booking. Its only members are the booking's `owner_id` and
`walker_id`; anyone else gets `404 booking_not_found`. A message's recipient
is whichever of the two didn't send it.

A chat is **open** (takes new messages) while the booking is `pending`,
`confirmed` or `in_progress`, and for **1 hour** after the walk ends
(`ended_at`) or a paid booking is cancelled (`cancelled_at`). An unpaid
booking never has a chat. After that the thread is read-only: it can still
be read, not sent to.

Each sent message is also pushed to both parties (the sender too, for their
other tabs) as a [`chat.message`](#11-realtime-events-get-events) event.

### Message object

```json
{
  "id": 7,
  "booking_id": 42,
  "sender_id": 3,
  "body": "On my way!",
  "image_url": "/uploads/chat-photos/<hex>.jpg",
  "sent_at": "2026-10-14T08:55:00Z",
  "read_at": null
}
```

- `body` and `image_url` are each nullable, never both `null`.
- `image_url` is relative to the API host, like `avatar_url`.
- `read_at` is `null` until the recipient reads it. Nothing marks messages
  read yet, so today it's always `null` and unread counts only grow until the
  chat closes.

### POST `/bookings/:id/messages` — either party

Sends a message (ST09, ST10): text, one photo, or both.

**Request** — `multipart/form-data`, whole body ≤ 5 MB

| Field | Type | Rules |
|---|---|---|
| `body` | string | optional, max 2000 chars; trimmed, and blank counts as absent |
| `photo` | file | optional; JPEG, PNG or WebP, detected from the bytes |

At least one of `body` / `photo` is required.

**201 Created** → `{ "data": <Message> }`

| Status | `code` | When (in the order they're checked) |
|---|---|---|
| 401 | `unauthenticated` | |
| 422 | `photo_too_large` | Body over 5 MB |
| 400 | `malformed_request` | Not a valid multipart form |
| 422 | `validation_failed` | `body` over 2000 chars |
| 422 | `message_empty` | No `photo` and `body` missing or blank |
| 422 | `photo_empty`, `photo_unsupported_type` | Empty file, or not JPEG/PNG/WebP |
| 404 | `booking_not_found` | |
| 409 | `chat_closed` | Chat isn't open (see above) |
| 500 | `message_send_failed`, `photo_read_failed`, `photo_store_failed` | |

### GET `/bookings/:id/messages` — either party

A booking's thread, newest first (by `id`), a page at a time. Works after
the chat has closed.

**Query**

| Param | Rules |
|---|---|
| `limit` | optional, 1–50; omitted or `0` means 20 |
| `before` | optional, the previous page's `next_cursor` (a message `id`) |

**200 OK**

```json
{
  "data": {
    "messages": [<Message>, ...],
    "next_cursor": 7
  }
}
```

`messages` is `[]` when empty. `next_cursor` is `null` on the last page;
otherwise an integer to pass back as `before`.

| Status | `code` | When |
|---|---|---|
| 400 | `malformed_request` | Non-integer `limit`/`before` |
| 401 | `unauthenticated` | |
| 404 | `booking_not_found` | |
| 422 | `validation_failed` | `limit` out of range, `before` ≤ 0 |
| 500 | `message_list_failed` | |

### GET `/chats`

The caller's **open** chats, from both sides, latest activity first. Activity
is the last message's `sent_at`, else when the booking was paid. A chat that
gets a message while paging jumps above the cursor; the client sees it via
`chat.message` or by reloading the first page.

**Query**

| Param | Rules |
|---|---|
| `limit` | optional, 1–50; omitted or `0` means 20 |
| `before` | optional, the previous page's `next_cursor`, passed back untouched |

**200 OK**

```json
{
  "data": {
    "chats": [
      {
        "booking": {
          "id": 42,
          "code": "DOREMIFA",
          "status": "confirmed",
          "scheduled_at": "2026-10-14T09:00:00Z"
        },
        "counterpart": { "id": 9, "name": "Budi", "avatar_url": null },
        "dog": { "id": 5, "name": "Mochi", "avatar_url": "/uploads/avatars/<hex>.jpg" },
        "last_message": <Message | null>,
        "unread_count": 2,
        "activity_at": "2026-10-14T08:55:00Z"
      }
    ],
    "next_cursor": "MjAyNi0xMC0xNFQwODo1NTowMFp8NDI"
  }
}
```

- `counterpart` is the other party of the booking (the walker if the caller
  owns it, else the owner).
- `dog` is listed even if it was deleted since.
- `last_message` is `null` when nobody has written yet.
- `unread_count` counts the counterpart's messages with `read_at: null`.
- `chats` is `[]` when empty. `next_cursor` is `null` on the last page;
  otherwise opaque and URL-safe, like `GET /bookings/past`.

| Status | `code` | When |
|---|---|---|
| 400 | `invalid_cursor` | `before` isn't a `next_cursor` this API returned |
| 400 | `malformed_request` | Non-integer `limit` |
| 401 | `unauthenticated` | |
| 422 | `validation_failed` | `limit` out of range |
| 500 | `chat_list_failed` | |

### GET `/chats/unread`

Total unread messages across the caller's open chats (the sum of
`GET /chats`' `unread_count`), for the Chat tab badge.

**200 OK** → `{ "data": { "count": 3 } }`

| Status | `code` | When |
|---|---|---|
| 401 | `unauthenticated` | |
| 500 | `unread_count_failed` | |

---

## 11. Realtime events (`GET /events`)

### GET `/events`

A [Server-Sent Events](https://developer.mozilla.org/en-US/docs/Web/API/Server-sent_events)
stream of the caller's events. Cookie auth like every other route (no
`?token=`): `new EventSource(url, { withCredentials: true })`. Open **one**
per signed-in user; it carries every event type. The client never sends over
it, only over REST.

**200 OK**, `Content-Type: text/event-stream`, held open. Frames:

```text
: connected

event: chat.message
data: {"id":7,"booking_id":42,"sender_id":3,"body":"On my way!","image_url":null,"sent_at":"2026-10-14T08:55:00Z","read_at":null}

: ping
```

- `: connected` is sent right away (so `onopen` fires), `: ping` every 25 s
  while idle. Both are SSE comments; `EventSource` ignores them.
- `data` is the bare payload, no `{ "data": ... }` envelope.
- No event ids and no replay. Events missed while disconnected are gone:
  **refetch over REST on every (re)connect**. Events are never the only copy
  of state.
- The server closes a stream that falls too far behind; `EventSource`
  reconnects on its own.

| `event` | `data` | Sent to |
|---|---|---|
| `chat.message` | [Message](#message-object) | The booking's owner and walker, including the sender |

| Status | `code` | When |
|---|---|---|
| 401 | `unauthenticated` | Normal JSON error envelope, no stream |

---

## 12. Payment webhook (server-to-server)

### POST `/webhooks/payments/:provider`

Called by the payment provider, not the frontend. No cookie — authenticated
by the provider's signature. Only `stripe` is registered today
(`/api/v1/webhooks/payments/stripe`, header `Stripe-Signature`).

**Request** — the provider's raw event body, ≤ 64 KiB. Stripe events acted on:

| Event | Effect |
|---|---|
| `checkout.session.completed` with `payment_status: "paid"` | Booking → `pending` (or refunded if the booking was cancelled / its window plus a 2-minute grace has passed) |
| `checkout.session.async_payment_succeeded` | Same as above |
| `checkout.session.expired` | Payment attempt marked expired |
| anything else | Acknowledged, ignored |

**200 OK** (also for ignored events and repeated deliveries)

```json
{ "data": { "received": true } }
```

| Status | `code` | When |
|---|---|---|
| 400 | `webhook_too_large` | Body over 64 KiB |
| 400 | `malformed_webhook` | Body unreadable or not a valid event |
| 400 | `invalid_signature` | Signature doesn't verify |
| 404 | `payment_provider_not_found` | Unknown `:provider` |
| 500 | `payment_read_failed`, `payment_update_failed`, `payment_confirm_failed`, `refund_failed`, `refund_record_failed` | Provider will retry |

---

## 13. Static files

### GET `/uploads/<path>`

Serves uploaded images straight from `UPLOAD_DIR`. Not under `/api/v1`, no
auth. Build image URLs as `<API host>` + `avatar_url`.

---

## 14. Push notifications (Web Push)

Notifications reach the browser through its push service, even with the app
closed; there's no in-app notification list. A browser subscribes once with
`pushManager.subscribe()` and registers the result here. One row per browser:
registering an endpoint that already exists moves it to the caller.

### GET `/push/vapid-public-key`

**200 OK** → `{ "data": { "public_key": "BNc..." } }`: the server's VAPID public
key (unpadded base64url), passed to `pushManager.subscribe()` as
`applicationServerKey`.

| Status | `code` | When |
|---|---|---|
| 401 | `unauthenticated` | |

### POST `/push-subscriptions`

Body: the browser's `PushSubscription.toJSON()`, as-is (other fields such as
`expirationTime` are ignored).

```json
{
  "endpoint": "https://fcm.googleapis.com/fcm/send/dXk3...",
  "keys": { "p256dh": "BOr...", "auth": "k8J..." }
}
```

| Field | Rules |
|---|---|
| `endpoint` | required, URL, ≤ 2048 chars, `https://` on a known push service (Chrome/FCM, Firefox, Safari, Edge/WNS) |
| `keys.p256dh` | required, unpadded base64url, ≤ 200 chars |
| `keys.auth` | required, unpadded base64url, ≤ 100 chars |

**204 No Content**

| Status | `code` | When |
|---|---|---|
| 401 | `unauthenticated` | |
| 422 | `validation_failed` | field rules above |
| 422 | `unsupported_push_service` | endpoint isn't a known push service |
| 500 | `push_subscribe_failed` | |

### DELETE `/push-subscriptions`

Call on logout, before the session ends. Removes the caller's own row for this
endpoint; idempotent, and never says whether the endpoint existed.

Body: `{ "endpoint": "https://fcm.googleapis.com/fcm/send/dXk3..." }`

**204 No Content**

| Status | `code` | When |
|---|---|---|
| 401 | `unauthenticated` | |
| 422 | `validation_failed` | `endpoint` missing |
| 500 | `push_unsubscribe_failed` | |

### Push payload (to the service worker)

Sent by cmd/worker for booking lifecycle events and chat messages (to the
recipient only), to every browser the user turned notifications on in. The
service worker (`frontend/public/sw.js`) gets JSON `{ "title", "body", "url", "tag" }`:
`url` is a same-origin path opened on click (`/bookings/:id`, or `/chat/:id` for a
message), `tag` (`booking-12`, `chat-12`) collapses repeated notifications for one
booking or chat into one. A push not delivered within 20 minutes is dropped.

---

## Appendix: all error codes

| `code` | Status | Endpoints |
|---|---|---|
| `malformed_request` | 400 | Any JSON or multipart body route, review, past bookings, earnings, chat and message list query, walker search |
| `webhook_too_large` | 400 | Webhook |
| `malformed_webhook` | 400 | Webhook |
| `invalid_signature` | 400 | Webhook |
| `unauthenticated` | 401 | Every authenticated route |
| `invalid_cursor` | 400 | Past bookings list, chat list |
| `invalid_credentials` | 401 | Login |
| `route_not_found` | 404 | Any unregistered path/method, missing `/uploads/` file |
| `profile_not_found` | 404 | `/me*` |
| `walker_profile_not_found` | 404 | `GET`/`PUT /me/walker-profile`, `PUT /me/walker-profile/accepting-bookings` |
| `dog_not_found` | 404 | `/dogs/:id*` (incl. `GET /dogs/:id/reviews`), booking create, walker search |
| `booking_not_found` | 404 | `/bookings/:id*` (incl. messages) |
| `user_not_found` | 404 | `GET /users/:id`, `GET /users/:id/reviews` |
| `walker_not_found` | 404 | Booking create |
| `payment_provider_not_found` | 404 | Webhook |
| `email_taken` | 409 | Register |
| `walker_profile_exists` | 409 | `POST /me/walker-profile` |
| `location_required` | 409 | `POST /me/walker-profile`, `PUT /me` |
| `pending_review` | 409 | Booking create, accept |
| `booking_not_completed` | 409 | Review create |
| `review_already_submitted` | 409 | Review create |
| `dog_review_required` | 409 | Review create (walker) |
| `dog_review_not_allowed` | 409 | Review create (owner) |
| `walker_not_accepting_bookings` | 409 | Booking create |
| `walker_out_of_range` | 409 | Booking create |
| `walker_unavailable` | 409 | Booking create |
| `dog_already_booked` | 409 | Booking create |
| `too_many_waiting_bookings` | 409 | Booking create |
| `booking_not_payable` | 409 | Pay |
| `payment_window_expired` | 409 | Pay |
| `payment_already_made` | 409 | Pay |
| `booking_not_cancellable` | 409 | Cancel |
| `cancellation_reason_required` | 409 | Cancel (walker) |
| `booking_not_pending` | 409 | Accept, reject |
| `acceptance_window_expired` | 409 | Accept, reject |
| `booking_not_startable` | 409 | Start, owner-missing |
| `too_early_to_start` | 409 | Start |
| `start_window_closed` | 409 | Start |
| `invalid_start_code` | 409 | Start |
| `start_code_locked` | 409 | Start |
| `too_early_to_report` | 409 | Owner-missing |
| `report_window_closed` | 409 | Owner-missing |
| `booking_not_endable` | 409 | End |
| `early_end_reason_required` | 409 | End |
| `chat_closed` | 409 | Send message |
| `validation_failed` | 422 | Any JSON body route, plus query-validated routes (review, chat and message lists, walker search) (has `details`) |
| `self_booking` | 422 | Booking create |
| `invalid_schedule` | 422 | Booking create, walker search |
| `location_incomplete` | 422 | `PUT /me` |
| `avatar_required` | 422 | Avatar uploads |
| `avatar_too_large` | 422 | Avatar uploads |
| `avatar_empty` | 422 | Avatar uploads |
| `avatar_unsupported_type` | 422 | Avatar uploads |
| `photo_required` | 422 | End walk |
| `photo_too_large` | 422 | End walk, send message |
| `photo_empty` | 422 | End walk, send message |
| `photo_unsupported_type` | 422 | End walk, send message |
| `message_empty` | 422 | Send message |
| `unsupported_push_service` | 422 | Push subscribe |
| `*_failed` | 500 | Server-side failure; the prefix names the step |
