# Booking lifecycle

How a dog-walk booking moves from "Book" to "done", what each side can do at each moment, and who gets paid what.

## Notation

| Symbol | Meaning | Column |
|---|---|---|
| **B** | Owner taps "Book" | `requested_at` |
| **P** | Payment confirmed | `paid_at` |
| **T** | Scheduled walk time | `scheduled_at` |
| **d** | Walk length | `duration_minutes` (the dog's usual walk time, copied when booked) |
| **R** | Walker taps "I'm here, owner isn't" | `owner_missing_at` |
| **S** | Walk started (start code entered) | `started_at` |

The **slot** is T to T+d. Every example below uses **T = 14:00, d = 60 min, price Rp 50.000**.

Every time limit is enforced twice:
- by the API when someone acts, so a rule holds the moment its time passes;
- by a worker job that runs every minute and handles cases nobody acts on.

---

## 1. Statuses

```mermaid
stateDiagram-v2
    [*] --> awaiting_payment: owner taps Book (B)

    awaiting_payment --> pending: payment confirmed (P)
    awaiting_payment --> payment_expired: unpaid by B+30m (+2m grace)
    awaiting_payment --> cancelled: owner cancels

    pending --> confirmed: walker accepts
    pending --> rejected: walker rejects
    pending --> expired: no answer by P+20m
    pending --> cancelled: owner cancels

    confirmed --> in_progress: walker enters start code (S)
    confirmed --> cancelled: owner or walker cancels, or no-show

    in_progress --> completed: walker ends walk, or auto-end at S+2d

    completed --> [*]
    payment_expired --> [*]
    rejected --> [*]
    expired --> [*]
    cancelled --> [*]
```

| Status | Who sees it | Meaning |
|---|---|---|
| `awaiting_payment` | Owner only | Walker's slot is held while the owner pays |
| `pending` | Both | Paid; waiting for the walker to accept |
| `confirmed` | Both | Accepted; the owner has the start code |
| `in_progress` | Both | Dog is out walking |
| `completed` | Both | Walk done; walker's earning recorded; both owe a review |
| `payment_expired` / `rejected` / `expired` / `cancelled` | Both (once paid) | Ended without a walk |

---

## 2. Booking and paying (B → P)

```mermaid
gantt
    title From booking to acceptance
    dateFormat HH:mm
    axisFormat %H:%M
    section Owner pays
    Pay window (B to B+30m)          :active, 10:00, 10:30
    Grace for late webhooks (2m)     :10:30, 10:32
    Unpaid, auto expired             :crit, milestone, 10:32, 0m
    section Walker answers
    Accept or reject (P to P+20m)    :active, 10:10, 10:30
    No answer, auto expired + refund :crit, milestone, 10:30, 0m
```

*(In this example the owner paid at P = 10:10.)*

- **Booking rules:** T must be on a :00 or :30, at least 60 min ahead and at most 7 days ahead.
- **Payment:** the walker is notified only once payment is confirmed (P), never while it's unpaid.
- **Late payments:** a payment confirmed after the window (or after the owner cancelled) is refunded automatically.

| Outcome | Owner refund |
|---|---|
| Walker rejects | 100% |
| Walker doesn't answer by P+20m | 100% |
| Owner cancels while `pending` | 100% |

---

## 3. Before the walk (`confirmed`)

```mermaid
gantt
    title Confirmed walk (T = 14:00, d = 60m)
    dateFormat HH:mm
    axisFormat %H:%M
    section Owner cancels
    100% refund                        :done, 10:00, 12:00
    50% refund (T-2h to T+15m)         :active, 12:00, 14:15
    100% refund, walker is late        :done, 14:15, 15:00
    section Start walk
    Too early                          :10:00, 13:45
    Can start (T-15m to T+15m)         :active, 13:45, 14:15
    Can start, but walk is late        :crit, 14:15, 15:00
    section I am here, owner is not
    Can tap (T to T+15m)               :active, 14:00, 14:15
    section Automatic
    Marked late (T+15m)                :crit, milestone, 14:15, 0m
    Walker no-show, cancelled (T+d)    :crit, milestone, 15:00, 0m
```

### Key moments

| Time | What happens |
|---|---|
| **T − 2h** | Owner's free cancellation ends; from here the owner gets 50% back |
| **T − 15m** | Walker can start the walk (enters the owner's start code) |
| **T** | Walker can tap "I'm here, owner isn't" |
| **T + 15m** | Not started → walk is **late**. Both sides are notified. Owner can now cancel for 100%. The "I'm here" button disappears. |
| **T + d** | Still not started → **walker no-show**: auto-cancelled, owner refunded 100%. Start is closed. |

The late time is **min(T+15m, T+d)**, so a 10-minute walk is late at T+10m.

### Cancelling

```mermaid
flowchart TD
    A[Owner cancels a confirmed walk] --> B{Is the walk late?}
    B -- yes --> C[100% back<br/>walker earns 0]
    B -- no --> D{Before T-2h?}
    D -- yes --> E[100% back<br/>walker earns 0]
    D -- no --> F[50% back<br/>walker earns the other 50% minus fee]

    W[Walker cancels a confirmed walk] --> X[Reason required<br/>owner gets 100% back<br/>walker earns 0]
```

---

## 4. Owner doesn't show up ("I'm here, owner isn't")

The walker arrives but nobody hands over the start code. The walker taps **"I'm here, owner isn't"** at some time **R**, which must be between T and T+15m.

```mermaid
sequenceDiagram
    participant W as Walker
    participant App
    participant O as Owner
    participant Job as Worker (every 1m)

    Note over W: R (between T and T+15m)
    W->>App: I'm here, owner isn't
    App->>App: save R, walk can no longer be late
    App-->>O: Walker is at pickup.<br/>Give the code by min(R+15m, T+d)
    alt Owner gives the code in time
        W->>App: Start walk (code)
        Note over App: Normal walk, not late, no penalty
    else Deadline passes
        Job->>App: cancel as owner no-show
        App-->>O: 100% refunded
        App-->>W: Cancelled, nothing earned (the report is only your word)
    end
```

```mermaid
gantt
    title Walker tapped at R = 14:05
    dateFormat HH:mm
    axisFormat %H:%M
    section Owner
    Give the code (R to R+15m)         :active, 14:05, 14:20
    No code, cancelled, 100% refund    :crit, milestone, 14:20, 0m
    section Start walk
    Can start, never late              :done, 14:05, 14:20
    Closed                             :14:20, 15:00
```

| Rule | Value |
|---|---|
| When the button works | T to T+15m (before the walk would be late) |
| Owner's deadline | **min(R + 15m, T + d)**, never past the end of the slot |
| Owner cancels during the wait | 50% back (a late cancellation: the owner chose it; doing nothing until the deadline refunds 100%) |
| Tapping twice | No effect |
| Walk late at the same moment | The database processes one first; the other is refused or skipped |

---

## 5. During the walk (`in_progress`)

```mermaid
gantt
    title Walk started at S = 14:05 (d = 60m)
    dateFormat HH:mm
    axisFormat %H:%M
    section End walk
    Ends early, reason needed (before S+0.8d)   :active, 14:05, 14:53
    Normal end, photo only                      :done, 14:53, 16:05
    section Automatic
    Reminder to end (S+d+15m)                   :crit, milestone, 15:20, 0m
    Auto-ended (S+2d)                           :crit, milestone, 16:05, 0m
```

| Time | What happens |
|---|---|
| **S** | Walk starts; the owner is notified |
| **before S + 0.8d** | Walker can end the walk, but it counts as **ended early** and needs a reason |
| **after S + 0.8d** | Walker ends it with a photo; no reason needed |
| **S + d + 15m** | Still running → walker gets one "Did you forget to end?" reminder |
| **S + 2d** | Still running → **auto-ended** by the system (no photo); walker earns as normal |

---

## 6. After the walk (`completed`)

- **Earning:** the walker's earning is recorded in the `walker_earnings` ledger the moment the walk completes (a ledger only: there's no payout method yet).
- **Late penalty:** if the walk was late (`is_late`), 20% of the walker's earning is refunded to the owner.
- **Reviews:** both sides must review. Until they do, the owner can't book and the walker can't accept new walks.

---

## 7. Who gets what (Rp 50.000 walk, 10% platform fee)

| Outcome | Owner gets back | Walker earns | Platform keeps |
|---|---:|---:|---:|
| Walk on time | 0 | 45.000 | 5.000 |
| Walk ended early | 0 | 45.000 | 5.000 |
| Walk auto-ended | 0 | 45.000 | 5.000 |
| Walk started late | 9.000 | 36.000 | 5.000 |
| Owner cancels before T−2h | 50.000 | 0 | 0 |
| Owner cancels T−2h to T+15m | 25.000 | 22.500 | 2.500 |
| Owner no-show ("I'm here" + deadline passed) | 50.000 | 0 | 0 |
| Owner cancels a late walk | 50.000 | 0 | 0 |
| Walker cancels | 50.000 | 0 | 0 |
| Walker no-show (not started by T+d) | 50.000 | 0 | 0 |
| Walker rejects / doesn't answer | 50.000 | 0 | 0 |

**Late penalty:** 20% of what the walker would have earned (45.000 × 20% = 9.000).

Every refund is recorded on the booking (`refund_amount`) in the same transaction as the
status change, and queued in the payment outbox (`payment_tasks`). The worker's
`send_payment_tasks` job sends it to Stripe a few seconds later, retrying for up to about
5 hours if Stripe fails.

---

## 8. Background jobs (every minute)

| Job | Picks up | Does |
|---|---|---|
| `expire_unpaid_bookings` | `awaiting_payment` past B+30m+2m | Closes checkout → `payment_expired` |
| `expire_pending_bookings` | `pending` past P+20m | Refund 100% → `expired` |
| `detect_late_walks` | `confirmed`, not started by T+15m, no "I'm here" | Sets `is_late`, notifies both |
| `cancel_no_show_walks` | `confirmed` past T+d, or past the owner's deadline | Walker no-show and owner no-show: both 100% refund |
| `remind_unended_walks` | `in_progress` past S+d+15m | One reminder to the walker |
| `auto_end_walks` | `in_progress` past S+2d | Completes the walk, records the walker's earning |

"Closes checkout" and "refund" only queue the Stripe call; `send_payment_tasks` (every 5 s)
makes it.

---

## 9. Where the numbers live

| Rule | Value | Constant | File |
|---|---|---|---|
| Booking alignment / lead / max | :00 or :30, ≥ 60m, ≤ 7d | `SlotInterval`, `MinLead`, `MaxAdvance` | `backend/pkg/schedule/schedule.go` |
| Pay window + grace | 30m + 2m | `paymentWindow`, `paymentConfirmGrace` | `backend/internal/booking/service.go` |
| Walker answer window | 20m | `acceptanceWindow` | `backend/internal/booking/service.go` |
| Start opens | T − 15m | `startEarlyWindow` | `backend/internal/booking/service.go` |
| Ended-early threshold | 0.8 × d | `earlyEndRatio` | `backend/internal/booking/service.go` |
| Free cancel / partial refund | T − 2h / 50% | `lateCancelWindow`, `lateCancelRefundPercent` | `backend/internal/booking/cancellation.go` |
| Late after | T + 15m | `lateAfter` | `backend/internal/booking/late.go` |
| Owner wait, reminder, auto-end | 15m, 15m, 2 × d | `ownerWait`, `endReminderAfter`, `autoEndFactor` | `backend/internal/booking/timeouts.go` |
| Platform fee / late penalty | 10% / 20% | `platformFeePercent`, `latePenaltyPercent` | `backend/internal/earning/service.go` |
