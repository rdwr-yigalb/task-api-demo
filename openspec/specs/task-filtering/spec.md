# task-filtering Specification

## Purpose
TBD - created by archiving change query-completed-tasks. Update Purpose after archive.
## Requirements
### Requirement: Filter tasks by status
The API SHALL accept a `status` query parameter on GET /api/tasks to filter tasks by their status value.

#### Scenario: Query completed tasks
- **WHEN** client sends GET /api/tasks?status=completed
- **THEN** system returns only tasks where status equals "completed"

#### Scenario: Query pending tasks
- **WHEN** client sends GET /api/tasks?status=pending
- **THEN** system returns only tasks where status equals "pending"

#### Scenario: Query in-progress tasks
- **WHEN** client sends GET /api/tasks?status=in_progress
- **THEN** system returns only tasks where status equals "in_progress"

### Requirement: Backward compatibility without query parameters
The API SHALL return all tasks when no status query parameter is provided.

#### Scenario: Request without query parameters
- **WHEN** client sends GET /api/tasks without query parameters
- **THEN** system returns all tasks regardless of status

### Requirement: Invalid status handling
The API SHALL reject requests with invalid status values.

#### Scenario: Invalid status value
- **WHEN** client sends GET /api/tasks?status=invalid_value
- **THEN** system returns 400 Bad Request with error message "invalid status: must be 'pending', 'in_progress', or 'completed'"

### Requirement: Empty result handling
The API SHALL return an empty array when no tasks match the filter criteria.

#### Scenario: No completed tasks exist
- **WHEN** client sends GET /api/tasks?status=completed and no completed tasks exist
- **THEN** system returns 200 OK with empty array []

### Requirement: Case-sensitive status matching
The API SHALL perform case-sensitive matching on status values.

#### Scenario: Status with different case
- **WHEN** client sends GET /api/tasks?status=Completed
- **THEN** system returns 400 Bad Request with error message indicating invalid status

