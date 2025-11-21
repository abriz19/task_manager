# Task Manager REST API Documentation

**Base URL:** `http://localhost:8080`  
**Content-Type:** `application/json`

## Overview

A simple, clean Task Management API built with Go and Gin Framework.  
All data is stored in memory (will reset on server restart).

## Task Model

```json
{
  "id": 1,
  "title": "string",
  "description": "string (optional)",
  "due_date": "string (YYYY-MM-DD, optional)",
  "status": "pending | in-progress | completed",
  "created_at": "2025-11-21T10:30:45.123Z",
  "updated_at": "2025-11-21T12:15:20.456Z"
}
```

### New Features

- Data is now **persistent** across restarts
- Uses real MongoDB with proper ObjectID
- Same endpoints, fully backward compatible

### MongoDB Setup

1. Run MongoDB locally:
   ```bash
   docker run -d -p 27017:27017 --name mongo mongo:latest
   ```
