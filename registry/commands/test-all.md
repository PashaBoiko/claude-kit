---
title: Run All Tests
description: Run all project tests and analyze any failures
allowed-tools: ["Bash", "Read", "Grep", "Glob"]
---

Run all tests in this project and analyze the results:

1. Detect the test framework from project files (go test, pytest, jest, cargo test, etc.)
2. Run the full test suite
3. If any tests fail:
   - Read the failing test files
   - Analyze the error messages
   - Identify the root cause
   - Suggest fixes
4. Report a summary: total, passed, failed, skipped
