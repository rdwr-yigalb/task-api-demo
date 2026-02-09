## Why

The current task API returns all tasks without filtering capabilities. Users need to retrieve only completed tasks for reporting, archiving, or review purposes without fetching the entire task list and filtering client-side, which is inefficient for large datasets.

## What Changes

- Add query parameter support to the GET /api/tasks endpoint to filter tasks by status
- Enable filtering by "completed" status specifically
- Maintain backward compatibility - endpoint without query params returns all tasks as before

## Capabilities

### New Capabilities
- `task-filtering`: Query parameter-based filtering for the task list endpoint, supporting status-based filtering

### Modified Capabilities

## Impact

- Affected code: `internal/handlers/tasks.go` (ListTasks handler)
- Affected code: `internal/storage/memory.go` (storage layer query methods)
- API: GET /api/tasks endpoint gains optional query parameters
- Backward compatible: Existing clients without query params continue to work unchanged
