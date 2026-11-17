// Entity types mirroring dogwalk/backend/docs/api-contract.md. Field names stay
// snake_case, exactly as the API sends them. Timestamps are RFC 3339 strings,
// money is whole rupiah.

export type FieldError = {
  field: string
  code: string
  param?: string
}

export type ApiErrorBody = {
  code: string
  message: string
  details?: FieldError[]
}

// POST /auth/register, POST /auth/login. There are no account roles: a user
// is a walker if they have a walker profile (GET /me/walker-profile).
export type AuthUser = {
  id: number
  email: string
}

// GET/PUT /me. address/latitude/longitude are all set or all null.
export type Profile = {
  id: number
  name: string
  email: string
  phone: string
  avatar_url: string | null
  address: string | null
  latitude: number | null
  longitude: number | null
}

export type DogSize = 'toy' | 'small' | 'medium' | 'large' | 'giant'
export type EnergyLevel = 'low' | 'moderate' | 'high' | 'very_high'
export type LeashBehavior = 'calm' | 'pulls' | 'lunges' | 'reactive'
export type Temperament = 'independent' | 'stubborn' | 'aloof'
export type AgeGroup = 'young' | 'adult' | 'senior'
export type DogSex = 'male' | 'female'

export type Dog = {
  id: number
  name: string
  breed: string
  sex: DogSex
  birth_date: string // YYYY-MM-DD
  size: DogSize
  energy_level: EnergyLevel
  leash_behavior: LeashBehavior
  temperament: Temperament
  is_reactive: boolean
  is_escape_artist: boolean
  avg_walk_time_minutes: number
  feeding_permissions: string
  special_needs: string
  vaccination_info: string
  other_notes: string
  avatar_url: string | null
  created_at: string
  updated_at: string
}

export type WalkerProfile = {
  user_id: number
  service_radius_km: number
  accepted_sizes: DogSize[]
  accepted_energy_levels: EnergyLevel[]
  handled_leash_behaviors: LeashBehavior[]
  handled_temperaments: Temperament[]
  accepted_age_groups: AgeGroup[]
  handles_reactive_dogs: boolean
  handles_escape_artists: boolean
  accepting_bookings: boolean
  created_at: string
  updated_at: string
}

export type BookingStatus =
  | 'awaiting_payment'
  | 'pending'
  | 'confirmed'
  | 'in_progress'
  | 'completed'
  | 'payment_expired'
  | 'rejected'
  | 'expired'
  | 'cancelled'

export type Booking = {
  id: number
  code: string
  status: BookingStatus
  owner_id: number
  walker_id: number
  dog_id: number
  scheduled_at: string
  duration_minutes: number
  address: string
  latitude: number
  longitude: number
  instructions: string | null
  total_price: number
  requested_at: string
  payment_deadline_at: string
  paid_at: string | null
  acceptance_deadline_at: string | null
  responded_at: string | null
  start_code: string | null // owner's view only; always null for the walker
  // Walker's view only (null for the owner): start-code tries left. At 0 the
  // walk can't be started and ends like any unstarted one.
  start_attempts_left: number | null
  // The walker's "I'm here, owner isn't": when they reported the owner missing,
  // and, while still confirmed, when the owner must hand over the start code by
  // (the walk is cancelled as an owner no-show after). late_at: when an
  // unreported confirmed walk becomes late, which also closes reporting.
  owner_missing_at: string | null
  owner_deadline_at: string | null
  late_at: string | null
  started_at: string | null
  ended_at: string | null
  // Who completed it: the walker, or 'system' when they never ended it and it
  // was ended automatically (no photo). Null until completed.
  ended_by: EndedBy | null
  // Set when the walker ends the walk (ST07). end_photo_url is relative to
  // the API host. ended_early: it ran under 80% of duration_minutes (derived
  // by the server); early_end_reason is the walker's why, required then.
  end_photo_url: string | null
  early_end_reason: string | null
  ended_early: boolean
  cancelled_at: string | null
  cancellation_reason: string | null
  // 'system': the walker never started it and it was cancelled when its slot ended.
  cancelled_by: BookingSide | 'system' | null
  // Whole rupiah back to the owner: on cancelling, or a late walk's penalty on
  // completing. Null if nothing was refunded.
  refund_amount: number | null
  // The cancellation policy as it applies now, for the owner of a confirmed
  // booking (null otherwise): a full refund before free_cancellation_until,
  // late_cancellation_refund after it. The numbers live only in the backend.
  free_cancellation_until: string | null
  late_cancellation_refund: number | null
  is_late: boolean
  owner_reviewed_at: string | null
  walker_reviewed_at: string | null
  created_at: string
  updated_at: string
}

// The caller's side of one booking: owner on some, walker on others. Decided
// per booking from owner_id/walker_id, never from the user's role.
export type BookingSide = 'pet-owner' | 'walker'

export type EndedBy = 'walker' | 'system'

export type PersonSummary = {
  id: number
  name: string
  avatar_url: string | null
}

export type DogSummary = {
  id: number
  name: string
  breed: string
  avatar_url: string | null
}

// GET /bookings and GET /bookings/past items: the booking plus who and
// what it's for.
export type BookingListItem = Booking & {
  owner: PersonSummary
  walker: PersonSummary
  dog: DogSummary
}

// GET /bookings/past: one page, latest walk first. Pass next_cursor (opaque)
// as ?before= for the next page; it's null on the last one.
export type BookingPage = {
  bookings: BookingListItem[]
  next_cursor: string | null
}

// POST /bookings, POST /bookings/:id/pay. checkout_url is null only when
// create couldn't open the checkout (retry with /pay).
export type Checkout = {
  checkout_url: string | null
  booking: Booking
}

// A dog field a walker's profile can fail to cover, as GET /walkers names it.
// is_reactive / is_escape_artist only come up for a dog that is one.
export type MatchCriterion =
  | 'size'
  | 'is_reactive'
  | 'is_escape_artist'
  | 'energy_level'
  | 'leash_behavior'
  | 'age_group'
  | 'temperament'

// GET /walkers items: a walker whose service area covers the pickup point and
// who's free then, scored on how well they fit the dog. match_score is
// 0-100; mismatches lists what they don't cover, in the order above ([] for a
// full match).
export type WalkerMatch = {
  id: number
  name: string
  avatar_url: string | null
  distance_km: number
  match_score: number
  mismatches: MatchCriterion[]
}

// The walker side of a public profile: what they take on and how far they go.
export type PublicWalkerProfile = Pick<
  WalkerProfile,
  | 'service_radius_km'
  | 'accepted_sizes'
  | 'accepted_energy_levels'
  | 'handled_leash_behaviors'
  | 'handled_temperaments'
  | 'accepted_age_groups'
  | 'handles_reactive_dogs'
  | 'handles_escape_artists'
>

// GET /users/:id: someone's public profile. walker is null unless they can be
// booked as a walker (a walker profile with accepting_bookings on). Their
// rating comes from GET /users/:id/reviews' summary.
export type PublicProfile = {
  id: number
  name: string
  avatar_url: string | null
  walker: PublicWalkerProfile | null
}

// A review someone received, in one side of a booking (reviewee_role).
export type Review = {
  id: number
  booking_id: number
  reviewee_id: number
  reviewee_role: BookingSide
  rating: number // 1-5
  comment: string | null
  reviewer: PersonSummary
  created_at: string
}

// POST /bookings/:id/reviews: what the caller just wrote. reviewee_role
// "walker" means the owner wrote it; dog_review is the walker's review of the
// dog, null for the owner.
export type SubmittedReview = {
  review: {
    id: number
    booking_id: number
    reviewer_id: number
    reviewee_id: number
    reviewee_role: BookingSide
    rating: number
    comment: string | null
    created_at: string
  }
  dog_review: {
    id: number
    booking_id: number
    reviewer_id: number
    dog_id: number
    rating: number
    comment: string | null
    created_at: string
  } | null
}

// Every review someone has in one role, not just the current page.
// average_rating is null when review_count is 0.
export type ReviewSummary = { average_rating: number | null; review_count: number }

// A review a dog received from a walker (GET /dogs/:id/reviews).
export type DogReview = {
  id: number
  booking_id: number
  dog_id: number
  rating: number // 1-5
  comment: string | null
  reviewer: PersonSummary
  created_at: string
}

// GET /users/:id/reviews?as=… (Review) or GET /dogs/:id/reviews (DogReview):
// one page, newest first. Pass next_cursor as ?before= for the next page;
// it's null on the last one.
export type ReviewPage<R = Review> = {
  summary: ReviewSummary
  reviews: R[]
  next_cursor: number | null
}

// GET /earnings: the caller's walker earnings ledger, newest first. Amounts
// are whole rupiah; amount = gross_amount - fee_amount - penalty_amount. A ledger, not a
// payout: the money stays with the platform until payouts exist.
export type EarningKind = 'walk' | 'late_cancellation' | 'owner_no_show'

export type Earning = {
  id: number
  booking_id: number
  booking_code: string
  scheduled_at: string
  dog_name: string
  owner_name: string
  kind: EarningKind
  gross_amount: number
  fee_amount: number
  // A late walk's penalty (ST08), refunded to the owner; 0 otherwise.
  penalty_amount: number
  amount: number
  created_at: string
}

// GET /earnings: one page of the ledger, newest first. total_amount and
// earning_count cover the whole ledger, the same on every page. Pass
// next_cursor as ?before= for the next page; it's null on the last one.
export type Earnings = {
  total_amount: number
  earning_count: number
  // The rates new earnings are charged; each entry carries its actual fee and penalty.
  platform_fee_percent: number
  late_penalty_percent: number
  earnings: Earning[]
  next_cursor: number | null
}

// A chat message (GET /bookings/:id/messages, POST /bookings/:id/messages) and
// the payload of the chat.message event. Text, a photo, or both; image_url is
// relative to the API host. read_at is null until the recipient reads it.
export type Message = {
  id: number
  booking_id: number
  sender_id: number
  body: string | null
  image_url: string | null
  sent_at: string
  read_at: string | null
}

// Payload of the chat.read event, sent to both parties: reader_id has read the
// other party's messages in booking_id with id <= up_to, at read_at.
// booking.changed: a paid booking the caller is on changed (status, late
// flag, owner reported missing). It's refetched for the rest.
export type BookingChanged = {
  booking_id: number
}

export type ChatRead = {
  booking_id: number
  reader_id: number
  up_to: number
  read_at: string
}

// GET /bookings/:id/messages: one page of a thread, newest first. Pass
// next_cursor (a message id) as ?before= for older ones; null on the last page.
export type MessagePage = {
  messages: Message[]
  next_cursor: number | null
}

// GET /chats item: one booking's thread as the caller sees it. counterpart is
// the other party; last_message is null before anyone writes. activity_at is
// the last message's time, else when the booking was paid.
export type Chat = {
  booking: Pick<Booking, 'id' | 'code' | 'status' | 'scheduled_at'>
  counterpart: PersonSummary
  dog: PersonSummary
  last_message: Message | null
  unread_count: number
  activity_at: string
}

// GET /chats: one page of the caller's open chats, latest activity first.
// Pass next_cursor (opaque) as ?before= for the next page; it's null on the
// last one.
export type ChatPage = {
  chats: Chat[]
  next_cursor: string | null
}

// GET /chats/unread: unread messages across the caller's open chats (the sum
// of their unread_count), for the Chat tab badge.
export type UnreadCount = {
  count: number
}

// GET /push/vapid-public-key: pushManager.subscribe()'s applicationServerKey.
export type VapidPublicKey = {
  public_key: string
}
