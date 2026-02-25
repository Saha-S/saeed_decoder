# FAQ for Reviewer

## Why do you use an interface for the repository?
To keep the service independent from concrete infrastructure details and support dependency inversion.

## Why is file logic not inside the service?
Service contains business workflows; technical encode/decode implementation belongs to repository.

## Why do you have a domain layer?
It defines stable domain types and domain error concepts independent from infrastructure.

## Why is `main.go` very small?
It only wires dependencies, parses CLI input, and delegates execution to the service layer.

## Why do you have both `learning` and `review` folders?
`learning` is for drafts and personal notes; `review` is final reviewer-facing documentation.

## What is the difference between learning and review?
`learning` is exploratory material, while `review` is final and traceable documentation for evaluation.
