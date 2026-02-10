# Event Service

HTTP service for event creation, updates, and promo management (simple promos, early promos, bundles).

**Ports**
| Service | Container Port | Host Port (default) | Purpose |
| --- | --- | --- | --- |
| event-service | `6660` | `6660` | HTTP API + Swagger UI |
| event-debezium | `8083` | `8083` | Debezium Connect REST |
| event-db | `5432` | not exposed | PostgreSQL primary (internal) |
| event-db-replica | `5432` | not exposed | PostgreSQL replica (internal) |

**External Dependencies (infra_shared, defaults)**
| Service | Host:Port | Purpose |
| --- | --- | --- |
| Kafka | `kafka:29092` | Event topics, transfers |
| OTEL Collector | `otel-collector:4317` | Traces/Logs export |
| Elasticsearch | `elasticsearch:9200` | Debezium index target |

Swagger UI (default): `http://localhost:6660/swagger/`

All API endpoints are prefixed with `/api/v1` and require `Authorization: Bearer <JWT>`.

**Common Types**
Dates use RFC3339 (example: `2026-09-10T09:00:00Z`).

**Promo**
| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `code` | string | yes | Promo code |
| `type` | string | yes | Discount type (e.g. `percent`) |
| `value` | float64 | yes | Discount value |
| `sector` | string | no | Sector filter |

**Early**
| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `code` | string | yes | Promo code |
| `type` | string | yes | Discount type |
| `value` | float64 | yes | Discount value |
| `sector` | string | no | Sector filter |
| `valid_until` | time (RFC3339) | yes | Expiration time |

**Bundle**
| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `code` | string | yes | Bundle code |
| `sector` | string | no | Sector filter |
| `buy_count` | int64 | yes | Items to buy |
| `get_count` | int64 | yes | Items to get |

**Endpoints**
| Method | Path | Description | Success |
| --- | --- | --- | --- |
| `POST` | `/api/v1/events` | Create event with tickets and promos | `201` |
| `PUT` | `/api/v1/events` | Update event details | `204` |
| `POST` | `/api/v1/promos` | Add promos to an event | `201` |
| `POST` | `/api/v1/promos/search` | Get promos by filter | `200` |

**POST /api/v1/events**
Request body: `CreateEventReq`

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `venue_id` | int64 | yes | Venue ID |
| `name` | string | yes | Event name |
| `date_start` | time (RFC3339) | yes | Event start date |
| `post_date` | time (RFC3339) | yes | Post date |
| `sale_start_date` | time (RFC3339) | yes | Sale start date |
| `max_price_cof` | float64 | yes | Max price coefficient |
| `min_price_cof` | float64 | yes | Min price coefficient |
| `constructor` | array of TicketConstructor | no | Ticket sector constructor |
| `promos` | array of Promo | no | Simple promos |
| `early` | array of Early | no | Early promos |
| `bundles` | array of Bundle | no | Bundle promos |

TicketConstructor:
| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `name` | string | yes | Sector display name |
| `type` | string | yes | Sector type |
| `price` | int64 | yes | Base price |
| `rows_count` | int64 | yes | Rows count |
| `seats_per_row` | int64 | yes | Seats per row |

Response body: `CreateEventResp`
| Field | Type | Description |
| --- | --- | --- |
| `event_id` | int64 | Created event ID |

Errors: `400`, `401`, `500`.

**PUT /api/v1/events**
Request body: `UpdateEventReq`

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `event_id` | int64 | yes | Event ID |
| `name` | string | yes | Event name |
| `date_start` | time (RFC3339) | yes | Event start date |
| `max_price_cof` | float64 | yes | Max price coefficient |
| `min_price_cof` | float64 | yes | Min price coefficient |

Response: `204 No Content`.

Errors: `400`, `401`, `500`.

**POST /api/v1/promos**
Request body: `AddPromoReq`

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `event_id` | int64 | yes | Event ID |
| `promos` | array of Promo | no | Simple promos |
| `early` | array of Early | no | Early promos |
| `bundles` | array of Bundle | no | Bundle promos |

Response body: `AddPromoResp`
| Field | Type | Description |
| --- | --- | --- |
| `promo_ids` | array of int64 | Created promo IDs |
| `early_ids` | array of int64 | Created early promo IDs |
| `bundle_ids` | array of int64 | Created bundle promo IDs |

Errors: `400`, `401`, `500`.

**POST /api/v1/promos/search**
Request body: `MyPromosReq`

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `event_id` | int64 | no | Filter by event ID |
| `limit` | int64 | yes | Limit |
| `offset` | int64 | yes | Offset |

Response body: `MyPromosRes`
| Field | Type | Description |
| --- | --- | --- |
| `promos` | array of Promo | Simple promos |
| `early` | array of Early | Early promos |
| `bundles` | array of Bundle | Bundle promos |

Errors: `400`, `401`, `500`.
