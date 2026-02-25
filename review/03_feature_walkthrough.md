# Feature Walkthrough

## Feature: Decode art string
1. Entry point: `app/cmd/main.go` (`main`, `parseArgs`)
2. Service layer: `app/internal/service/art_service.go` (`ArtService.Execute`)
3. Repository layer: `app/internal/repository/text_art_repository.go` (`TextArtRepository.Decode`)
4. Domain objects: `app/internal/domain/art.go` (`Request`, `Result`, `ValidationError`)
5. Execution chain:
   `app/cmd/main.go -> service.ArtService.Execute -> repository.TextArtRepository.Decode`

## Feature: Encode art string
1. Entry point: `app/cmd/main.go` (`main`, `parseArgs`)
2. Service layer: `app/internal/service/art_service.go` (`ArtService.Execute`)
3. Repository layer: `app/internal/repository/text_art_repository.go` (`TextArtRepository.Encode`)
4. Domain objects: `app/internal/domain/art.go` (`Request`, `Result`)
5. Execution chain:
   `app/cmd/main.go -> service.ArtService.Execute -> repository.TextArtRepository.Encode`

## Feature: Multi-line processing
1. Entry point: `app/cmd/main.go` (`--multiline`)
2. Service layer: `app/internal/service/art_service.go` (`ArtService.Execute`, `executeMultiLine`)
3. Repository layer: `app/internal/repository/text_art_repository.go` (`Decode` or `Encode`)
4. Domain objects: `app/internal/domain/art.go` (`Request.MultiLine`)
5. Execution chain:
   `app/cmd/main.go -> service.ArtService.Execute -> service.executeMultiLine -> repository.TextArtRepository.Decode/Encode`

## Feature: Error output for invalid input
1. Entry point: `app/cmd/main.go` (`main`, `parseArgs`)
2. Service layer: `app/internal/service/art_service.go` (`ArtService.Execute`)
3. Repository layer: `app/internal/repository/text_art_repository.go` (`Decode` validations)
4. Domain objects: `app/internal/domain/art.go` (`ValidationError`)
5. Execution chain:
   `app/cmd/main.go -> service.ArtService.Execute -> domain.ValidationError -> print Error`
