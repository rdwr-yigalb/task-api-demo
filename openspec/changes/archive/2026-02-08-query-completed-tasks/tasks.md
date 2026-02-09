## 1. Storage Layer Updates

- [x] 1.1 Add GetByStatus method to MemoryStorage in internal/storage/memory.go
- [x] 1.2 Implement filtering logic to return tasks matching the specified status
- [x] 1.3 Ensure GetByStatus returns empty slice when no tasks match

## 2. Handler Updates

- [x] 2.1 Update ListTasks handler in internal/handlers/tasks.go to read status query parameter
- [x] 2.2 Add status validation logic to check against valid TaskStatus values
- [x] 2.3 Return 400 Bad Request error for invalid status values with descriptive message
- [x] 2.4 Call GetByStatus when status parameter is provided, otherwise call GetAll
- [x] 2.5 Ensure backward compatibility - no query params returns all tasks

## 3. Testing

- [x] 3.1 Test GET /api/tasks?status=completed returns only completed tasks
- [x] 3.2 Test GET /api/tasks?status=pending returns only pending tasks
- [x] 3.3 Test GET /api/tasks?status=in_progress returns only in-progress tasks
- [x] 3.4 Test GET /api/tasks without query params returns all tasks
- [x] 3.5 Test invalid status value returns 400 error with correct message
- [x] 3.6 Test empty result when no tasks match the filter
