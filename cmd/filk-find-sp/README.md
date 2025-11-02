# filk-find-sp

Manage a pool of verified storage provider candidates.

## Quick Start

```bash
# Get 5 SPs from pool (refills if needed)
filk-find-sp

# Get 10 SPs with custom price limit
filk-find-sp -n 10 --max-price 0.0000001

# Test with mock data
filk-find-sp --mock -n 3
```

## Architecture

Three-stage flow:
1. Check pool for available candidates
2. Refill pool via crawl if needed
3. Output best candidates

## Pool Management

SPs move through lifecycle states:
- `candidate` - Added by filk-find-sp from crawl
- `in_use` - Being used by filk-make-deals
- `active` - Has successful deal
- `deal_failed` - Deal attempt failed
- `retrieval_failed` - Content not retrievable

filk-find-sp only writes `candidate` status. Other commands
update status based on deal and retrieval results.

## Database

Uses two tables:
- `crawl_results` - Immutable log of all SP tests
- `sp_pool` - Mutable pool with lifecycle tracking

Plus `system_cache` for StateListMiners (30min lifetime).

## Implementation Status

**Complete:**
- Pool management (check, refill, output)
- Mock mode for testing
- Database schema

**TODO:**
- Real SP crawling (libp2p + Lotus)
- StateListMiners integration
- Boost protocol support
