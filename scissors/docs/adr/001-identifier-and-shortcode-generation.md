# ADR 001: Identifier & Short Code Generation Strategy

* **Status:** Accepted
* **Date:** 2026-12-19

## Context
The URL Shortener API requires two identifiers per record:
1. An internal `id` returned in JSON responses (e.g., `"id": "1"`).
2. A public `shortCode` exposed in URL paths (`GET /shorten/{shortCode}`, `PUT`, `DELETE`, `/stats`) used to look up and redirect users.

We needed to choose generation strategies that keep shortened URLs compact, prevent attackers from enumerating/guessing private links, align with the API specification, and avoid unnecessary third-party dependencies.

## Decision
1. **Public `shortCode`:** Generate a **6-character Base62 string** (`a-z`, `A-Z`, `0-9`) using Go's standard library **`crypto/rand`**.
2. **Internal `id`:** Use a **sequential integer primary key** (`1, 2, 3...`), serialized as a string (`strconv.Itoa`) in JSON responses.

## Consequences

### Positive
* **Compact & Shareable URLs:** A 6-character Base62 code (`aB9x2Q`) keeps URLs short, unlike a 36-character UUIDv4 (`550e8400-...`), which defeats the purpose of a URL shortener.
* **High Security / Unguessable Links:** Base62 over 6 slots yields 62^6 (~56.8 billion) permutations, and OS-level entropy from `crypto/rand` prevents attackers from predicting sequential codes (unlike `math/rand`).
* **Zero External Dependencies:** Both `crypto/rand` and `strconv` are part of Go's standard library.
* **Database Efficiency & Spec Alignment:** Sequential integer primary keys avoid B-tree index fragmentation and match the `"id": "1"` format specified in the API contract, while remaining safe from IDOR/enumeration attacks because no API route accepts `id` for lookups.

### Negative / Trade-offs
* **Collision Checks Required:** Random 6-character codes have a small non-zero collision probability as the dataset grows, requiring a unique database constraint and a retry loop on insert.
* **Single-Node ID Sequence:** Sequential integers rely on a single database counter; if the system ever scales to multi-region distributed writes, the internal `id` would need to migrate to UUIDv7/ULID.
