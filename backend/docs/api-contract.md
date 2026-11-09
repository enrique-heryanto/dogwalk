# Dogwalk API contract

Covers every route currently registered in `internal/app.Wire`. Base URL is
`http://localhost:8080` locally; every route below is under `/api/v1` unless
noted.

There are no account roles. Every account can book walks as a pet owner, and
is a walker if it has a [walker profile](#4-walker-profile-mewalker-profile).
Where an action belongs to one side of a booking (pay/cancel: its owner;
accept/reject: its walker), that's decided by the booking's `owner_id` /
`walker_id`, and anyone else gets `404 booking_not_found`.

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
| GET | `/bookings/:id` | cookie | 200 |
| POST | `/bookings/:id/pay` | cookie | 200 |
| POST | `/bookings/:id/cancel` | cookie | 200 |
| POST | `/bookings/:id/accept` | cookie | 200 |
| POST | `/bookings/:id/reject` | cookie | 200 |
| POST | `/bookings/:id/reviews` | cookie | 201 |
| GET | `/users/:id/reviews` | cookie | 200 |
| GET | `/dogs/:id/reviews` | cookie | 200 |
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
| `handled_leash_behaviors` | string[] | required, ≥ 1 item, no duplicates, each one of `calm`, `pulls`, `lunges`, `reactive` |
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
| `leash_behavior` | string | required, one of `calm`, `pulls`, `lunges`, `reactive` |
| `temperament` | string | required, one of `independent`, `stubborn`, `aloof` |
| `is_reactive` | boolean | required (present, not `null`) — `false` is valid |
| `is_escape_artist` | boolean | required (present, not `null`) — `false` is valid |
| `avg_walk_time_minutes` | integer | required, > 0. Becomes a booking's `duration_minutes` |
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

```
awaiting_payment ──pay webhook──▶ pending ──accept──▶ confirmed ─▶ in_progress ─▶ completed
       │                            │
       ├─ cancel ─▶ cancelled       ├─ cancel ─▶ cancelled   (refunded)
       └─ 30 min unpaid ─▶          ├─ reject ─▶ rejected    (refunded)
          payment_expired           └─ 20 min unanswered ─▶ expired (refunded)
```

`in_progress` and `completed` exist as statuses but no endpoint moves a
booking there yet.

| Rule | Value |
|---|---|
| Price | flat Rp 50.000 (`total_price: 50000`) |
| Payment window | 30 min from creation (`payment_deadline_at`) |
| Walker acceptance window | 20 min from payment (`acceptance_deadline_at`) |
| `scheduled_at` grid | on `:00` or `:30` |
| `scheduled_at` range | ≥ 60 min from now, ≤ 7 days from now |
| Walker ↔ pickup distance | within the walker's `service_radius_km` (≤ 50 km) |
| Walk length | dog's `avg_walk_time_minutes`, snapshotted as `duration_minutes` |

### Visibility

An account can be owner on one booking and walker on another; the side is
decided per booking by `owner_id` / `walker_id`, never by the account.

- As **owner**, the caller sees every booking they created, any status.
- As **walker**, the caller sees only bookings sent to them **that have been
  paid** (`paid_at` not null). An unpaid/expired-unpaid booking is invisible
  to the walker and returns `404 booking_not_found`.
- `GET /bookings` and `GET /bookings/:id` show both sides. Pay and cancel only
  find bookings where the caller is the owner; accept and reject only those
  where they're the (paid) walker. Anything else is `404 booking_not_found`.
- Someone else's booking, a missing id and a non-integer id all return
  `404 booking_not_found`.

### Booking object

```json
{
  "id": 1,
  "code": "DOREMIFA",
  "status": "awaiting_payment",
  "owner_id": 1,
  "walker_id": 2,
  "dog_id": 1,
  "scheduled_at": "2026-10-14T09:00:00Z",
  "duration_minutes": 45,
  "address": "Jl. Sudirman 1",
  "latitude": -6.21,
  "longitude": 106.82,
  "instructions": null,
  "total_price": 50000,
  "requested_at": "2026-10-13T10:00:00Z",
  "payment_deadline_at": "2026-10-13T10:10:00Z",
  "paid_at": null,
  "acceptance_deadline_at": null,
  "responded_at": null,
  "start_code": null,
  "started_at": null,
  "ended_at": null,
  "cancelled_at": null,
  "cancellation_reason": null,
  "is_late": false,
  "owner_reviewed_at": null,
  "walker_reviewed_at": null,
  "created_at": "2026-10-13T10:00:00Z",
  "updated_at": "2026-10-13T10:00:00Z"
}
```

| Field | Notes |
|---|---|
| `code` | 8 uppercase letters, human-facing booking reference |
| `status` | `awaiting_payment`, `pending`, `confirmed`, `in_progress`, `completed`, `payment_expired`, `rejected`, `expired`, `cancelled` |
| `paid_at`, `acceptance_deadline_at` | set when the payment webhook confirms |
| `responded_at` | set on accept/reject |
| `start_code` | 6 digits, set on accept. **Only shown to the owner** — always `null` in the walker's view |
| `cancelled_at` | set on cancel |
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
| 500 | `booking_create_failed`, `dog_read_failed`, `review_check_failed` | |

### GET `/bookings`

Every booking the caller is part of, from both sides in one list: all the
ones they made as owner, plus the paid ones sent to them as walker (visibility
rules above). The caller's role plays no part. Tell the sides apart by
comparing `owner_id` / `walker_id` with the caller's id (`GET /me`). Ordered
newest first (`requested_at` desc, then `id` desc). No pagination or filters
yet.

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

### POST `/bookings/:id/cancel` — the booking's owner

Allowed only from `awaiting_payment` (checkout is closed) or `pending`
(payment refunded, walker notified). No request body. Cancelling a
`confirmed` walk isn't supported yet.

**200 OK** → `{ "data": <Booking, status "cancelled", cancelled_at set> }`

| Status | `code` | When |
|---|---|---|
| 401 | `unauthenticated` | |
| 404 | `booking_not_found` | |
| 409 | `booking_not_cancellable` | Any status other than `awaiting_payment` / `pending` |
| 500 | `booking_cancel_failed`, `payment_read_failed`, `checkout_expire_failed`, `payment_update_failed`, `refund_failed`, `refund_record_failed` | |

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

---

## 8. Reviews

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

## 9. Payment webhook (server-to-server)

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

## 10. Static files

### GET `/uploads/<path>`

Serves uploaded images straight from `UPLOAD_DIR`. Not under `/api/v1`, no
auth. Build image URLs as `<API host>` + `avatar_url`.

---

## Appendix: all error codes

| `code` | Status | Endpoints |
|---|---|---|
| `malformed_request` | 400 | Any JSON or multipart body route, review list query, walker search |
| `webhook_too_large` | 400 | Webhook |
| `malformed_webhook` | 400 | Webhook |
| `invalid_signature` | 400 | Webhook |
| `unauthenticated` | 401 | Every authenticated route |
| `invalid_credentials` | 401 | Login |
| `route_not_found` | 404 | Any unregistered path/method, missing `/uploads/` file |
| `profile_not_found` | 404 | `/me*` |
| `walker_profile_not_found` | 404 | `GET`/`PUT /me/walker-profile`, `PUT /me/walker-profile/accepting-bookings` |
| `dog_not_found` | 404 | `/dogs/:id*` (incl. `GET /dogs/:id/reviews`), booking create, walker search |
| `booking_not_found` | 404 | `/bookings/:id*` |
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
| `booking_not_payable` | 409 | Pay |
| `payment_window_expired` | 409 | Pay |
| `payment_already_made` | 409 | Pay |
| `booking_not_cancellable` | 409 | Cancel |
| `booking_not_pending` | 409 | Accept, reject |
| `acceptance_window_expired` | 409 | Accept, reject |
| `validation_failed` | 422 | Any JSON body route, plus query-validated routes (review lists, walker search) (has `details`) |
| `self_booking` | 422 | Booking create |
| `invalid_schedule` | 422 | Booking create, walker search |
| `location_incomplete` | 422 | `PUT /me` |
| `avatar_required` | 422 | Avatar uploads |
| `avatar_too_large` | 422 | Avatar uploads |
| `avatar_empty` | 422 | Avatar uploads |
| `avatar_unsupported_type` | 422 | Avatar uploads |
| `*_failed` | 500 | Server-side failure; the prefix names the step |
