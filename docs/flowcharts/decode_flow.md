# Decode Flowchart

```text
(Start)
  |
  v
[Read CLI input]
  |
  v
{Parse args valid?} -- No --> [Print Error] --> (End)
  | Yes
  v
[Call service.Execute]
  |
  v
{Multiline mode?} -- Yes --> [Split by \\n and decode each line]
  | No
  v
[Decode one line]
  |
  v
{Bracket segment valid?} -- No --> [Return validation error] --> [Print Error] --> (End)
  | Yes
  v
[Build decoded output]
  |
  v
[Print output]
  |
  v
(End)
```

This flowchart represents the decode command execution path from CLI input to output.
It includes both success and error paths for malformed encoded segments.
