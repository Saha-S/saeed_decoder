# Decode Feature Flow (Final)

```text
(Start)
  |
  v
[Parse CLI command]
  |
  v
{Valid request?} -- No --> [Print Error] --> (End)
  | Yes
  v
[service.ArtService.Execute]
  |
  v
{Decode success?} -- No --> [Print Error] --> (End)
  | Yes
  v
[Print decoded output]
  |
  v
(End)
```

This diagram shows the final feature path used during reviewer presentation.
It includes both success and error branches.
