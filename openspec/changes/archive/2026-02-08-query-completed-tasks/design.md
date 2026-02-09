## Context

The current task API provides a GET /api/tasks endpoint that returns all tasks without any filtering capabilities. Users must retrieve the entire task list and filter client-side, which is inefficient for large datasets and increases network overhead. This design adds query parameter-based filtering to enable server-side filtering by task status.

The existing codebase uses:
- Go with Gorilla Mux for routing
- In-memory storage layer (MemoryStorage)
- Standard REST API patterns with JSON responses

## Goals / Non-Goals

**Goals:**
- Add query parameter support to GET /api/tasks for filtering by status
- Maintain backward compatibility with existing clients
- Keep the implementation simple and extensible for future filter types
- Follow existing code patterns and conventions

**Non-Goals:**
- Pagination (can be added separately if needed)
- Complex query languages or multiple filter combinations
- Filtering by other fields (title, description, dates) - can be added incrementally
- Performance optimization for large datasets (stay with in-memory storage)

## Decisions

### Query Parameter Approach
Use URL query parameters (`?status=completed`) rather than request body or custom headers.
- **Why**: RESTful standard for GET requests, easy to test and document
- **Alternatives considered**: POST with filter body (breaks REST semantics), custom headers (non-standard)

### Backward Compatibility
When no query parameters are provided, return all tasks as before.
- **Why**: Existing clients continue to work without changes
- **Implementation**: Check if query params exist; if not, call existing GetAll()

### Storage Layer Extension
Add a new `GetByStatus(status)` method to the storage interface rather than modifying GetAll().
- **Why**: Keeps concerns separated, easier to test, supports future filter types
- **Alternatives considered**: Adding filters to GetAll() (complicates signature, harder to extend)

### Status Validation
Validate the status query parameter against known TaskStatus values.
- **Why**: Fail fast with clear error messages for invalid input
- **Implementation**: Return 400 Bad Request if status value is invalid

## Risks / Trade-offs

**[Risk]** In-memory storage must scan all tasks to filter → **Mitigation**: Acceptable for current scale; can add indexing if needed later

**[Trade-off]** Adding new filter types requires new storage methods → **Acceptable**: Keeps code clean and testable
