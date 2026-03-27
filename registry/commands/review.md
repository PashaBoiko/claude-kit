---
title: Review Changes
description: Review current uncommitted changes for quality and issues
allowed-tools: ["Bash", "Read", "Grep", "Glob"]
---

Review all uncommitted changes in this repository:

1. Run `git diff` to see unstaged changes
2. Run `git diff --cached` to see staged changes
3. For each changed file, analyze:
   - Code quality and readability
   - Potential bugs or edge cases
   - Security concerns
   - Missing error handling
   - Test coverage gaps
4. Provide a structured review with severity ratings
