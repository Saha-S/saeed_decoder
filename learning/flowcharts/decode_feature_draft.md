# Decode Feature Draft Flowchart

```text
(Start)
  |
  v
[Receive CLI input]
  |
  v
{Input valid?} -- No --> [Return Error]
  | Yes
  v
[Create domain request]
  |
  v
[Execute service use case]
  |
  v
{Decode segment valid?} -- No --> [Return Error]
  | Yes
  v
[Return decoded output]
  |
  v
(End)
```

This is a draft planning flowchart created in `learning/flowcharts`.
The final presentation version is maintained in `docs/flowcharts` and `review/diagrams`.
