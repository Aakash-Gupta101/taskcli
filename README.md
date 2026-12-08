# taskcli

## Decisions

The course does not define these cases:

| Case | Behaviour |
|------|-----------|
| Unknown ID (`complete 99`, `delete 99`) | `complete 99: task not found` / `delete 99: task not found`, exit code 1 |
| Non-number ID (`complete abc`) | `invalid task id "abc"`, exit code 1 |
