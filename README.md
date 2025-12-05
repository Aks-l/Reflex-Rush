# Reflex Rush

Et flerspiller reaksjonsspill for mobil inspirert av Whack-a-Mole, med sanntids matchmaking, globale ledetavler og konkurransedyktige versus-modus.

## Beskrivelse

Reflex Rush er et tempofylt Android-spill som utfordrer spillernes reaksjonsevne gjennom korte, engasjerende økter på 1-3 minutter. Spillere trykker på fargede muldvarper som dukker opp tilfeldig på skjermen, konkurrerer om topp skorer på globale ledertavler eller møter andre spillere i flerspiller-kamper.

Prosjektet ble utviklet som en del av emnet PROG2052 Integrasjonsprosjekt ved NTNU, og demonstrerer fullverdig mobilspillutvikling med:

- **Frontend**: Godot 4.5 spillklient rettet mot Android
- **Backend**: Go 1.25 REST API og WebSocket-server
- **Database**: PostgreSQL med brukerhåndtering, ledertavler og matchmaking
- **Deployment**:
  - Docker Compose orkestrering
  - HAProxy for lastbalansering
  - Skript for utrulling til OpenStack skyinfrastruktur

### Hovedfunksjoner

- Raskt reaksjonsspill med enkel og engasjerende spillmekanikk
- Sanntids flerspiller matchmaking (casual og versus modus)
- Globale ledertavler med daglige, månedlige og årlige topplister
- Emote-system for spillerinteraksjon under kamper
- Tilpassbare innstillinger (vanskelighetsgrad, spawn-rater, visuelle effekter)
- Brukerstatistikk og profiler
- Musikk og lydeffekter
- Daglige kampgrenser (20 totalt, 10 rangerte)

## Etisk Designfilosofi

Reflex Rush er designet med et bevisst fokus på å ikke manipulere eller utnytte brukere, og unngår praksiser som er vanlige i moderne mobilspill. Eksempelvis *skinnerbokser* og *dark patterns*. Mer om etisk spilldesign: 
 - [Dark Patterns in the Design of Games - Zagal, José Pablo et al. (2013)](https://files.core.ac.uk/download/pdf/301007767.pdf).
 - [Behavioral design in video games - Trimbos Instituut: Van Rooij et al. (2021)](https://www.trimbos.nl/wp-content/uploads/2025/10/AF1965-Behavioral-design-in-video-games.pdf)

**Ingen Økonomisk Insentiv:**
- Fullstendig gratis uten inntektsmodell
- Ingen kjøp i appen, loot boxes eller pay-to-win mekanikker
- Ingen reklame eller datainnsamling for profitt
- Tenkt utgitt som åpen kildekode-programvare
- Bygget som et akademisk prosjekt uten profittmotiv

**Ingen Dark Patterns eller Manipulerende Design:**
- Ingen "energimekanismer" eller kunstige ventetimere
- Ingen manipulerende varsler eller påminnelser
- Ingen Skinnerboks-mekanismer
- Ingen psykologiske triks for å maksimere spilletid eller pengebruk

**Innebygd Tidsstyring:**
- Daglig kampgrense på 20 spill totalt, hvorav 10 kan være rangerte
- Spillknapper deaktiveres automatisk når grensene er nådd
- Grenser hjelper brukere med å håndtere spilletiden sin uten eksterne verktøy
- Korte 1-3 minutters økter oppmuntrer til sunne, korte spillperioder

Denne tilnærmingen lar spillere nyte spillet uten bekymring for å bli manipulert eller bruke for mye tid på spilling.

## Innholdsfortegnelse

- [Etisk Designfilosofi](#etisk-designfilosofi)
- [Installasjon](#installasjon)
- [Bruk](#bruk)
- [Arkitektur](#arkitektur)
- [Utvikling](#utvikling)
- [Testing](#testing)
- [Deployment](#deployment)
- [API-dokumentasjon](#api-dokumentasjon)
- [Bidra](#bidra)
- [Forfattere](#forfattere)
- [Lisens](#lisens)

## Installasjon

**For fullstendig installasjonsguide, se [`docs/INSTALLATION.md`](docs/INSTALLATION.md)**

Den komplette guiden dekker:
 - Backend-oppsett (Docker og manuelt)
 - Godot-prosjektimportering
 - Android SDK-konfigurasjon
 - APK-eksportering
 - OpenStack-deployment

### Forutsetninger

**For Backend-utvikling:**
- Go 1.25 eller høyere
- Docker og Docker Compose
- PostgreSQL (evt. Docker)

**For Spillutvikling:**
- [Godot Engine 4.5](https://godotengine.org/)
- Android SDK (for kompilering til apk)

**For Deployment:**
- Bash-terminal (WSL på Windows)
- OpenStack CLI-tilgang (for cloud-deployment)

### Rask Start - Backend

```bash
# Last ned repositoriet
git clone https://gitlab.stud.idi.ntnu.no/akselhw/prog2052_h25_grp6.git
cd prog2052_h25_grp6/backend

# Start alle tjenester med Docker Compose
docker-compose up -d

# Backend API tilgjengelig på http://localhost:8080
# API-dokumentasjon på http://localhost:8080/docs
```

### Manuell Backend-oppsett

```bash
cd backend

# Konfigurer databasetilkobling
cp config/db.json.example config/db.json
# Rediger db.json med dine PostgreSQL innstillinger

# Installer avhengigheter
go mod download

# Initialiser databaseskjema
psql -U postgres -d reflexrush -f DBSchema.sql

# Kjør serveren
go run main.go
```

### Godot-spilloppsett

1. Åpne Godot Engine 4.5
2. Importer prosjektet ved å velge `app/`-mappen
3. Oppdater backend-tilkoblingsinnstillinger i `app/autoload/globals.gd`:
   ```gdscript
   var backend_ip = "http://DIN_BACKEND_IP:8080"
   var ws_ip = "ws://DIN_BACKEND_IP:8080"
   ```
4. Trykk F5 for å kjøre spillet i Godot-editoren og test om backend-tilkoblingen fungerer.

### Android-eksportering

1. Konfigurer Android-eksporteringsinnstillinger i Godot (Export > Android)
2. Bruk den forhåndskonfigurerte `app/export_presets.cfg`
3. Eksporter APK fra Godot: Project > Export > Android

## Bruk

### Spille Spillet

1. **Hovedmeny**: Opprett konto eller spill som gjest
2. **Spillmodus**:
   - **Solo-spill**: Øv og konkurrer på ledertavler
   - **Versus-modus**: Sanntids 1v1-kamper med andre spillere
3. **Spillmekanikk**: Trykk på fargede knapper før de forsvinner
4. **Poenggivning**: Forskjellige knapper gir forskjellige poengsummer, med bonuser for raske reaksjoner og komboer
5. **Ledertavler**: Vis globale rangeringer (daglig/månedlig/årlig)

### Backend API-eksempler

```bash
# Statussjekk
curl http://localhost:8080/health

# Opprett bruker
curl -X POST http://localhost:8080/v1/users \
  -H "Content-Type: application/json" \
  -d '{"username":"spiller1", "password":"sikkertpassord123", "email":"spiller@eksempel.com"}'

# Hent ledetavle
curl http://localhost:8080/v1/scores/leaderboards/daily

# Vis full API-dokumentasjon
# Åpne nettleser til http://localhost:8080/docs
```

### WebSocket Matchmaking

Koble til `ws://localhost:8080/v1/ws/match` og send:

```json
{
  "type": "queue_me",
  "game_mode": "versus",
  "player_id": 1
}
```

Server svarer med kampdetaljer når motstander er funnet.

## Arkitektur

### Systemoversikt

```
┌─────────────────┐
│  Godot-klient   │ ←→ HTTP REST API
│   (Android)     │ ←→ WebSocket (Matchmaking)
└─────────────────┘
         ↓
┌─────────────────┐
│   HAProxy LB    │
└─────────────────┘
         ↓
┌─────────────────┐
│   Go Backend    │
│   (API Server)  │
└─────────────────┘
         ↓
┌─────────────────┐
│  PostgreSQL DB  │
└─────────────────┘
```

### Mappestruktur

```
.
├── app/                    # Godot-spillklient
│   ├── autoload/          # Globale singletons (Globals, MatchContext, Settings)
│   ├── api/               # REST API-klient (restapi.gd)
│   ├── server/            # WebSocket-håndterer (wshandler.gd)
│   ├── game/              # Kjernespilllogikk
│   ├── menus/             # UI-skjermer
│   └── moles/             # Muldvarpressurser og typer
├── backend/               # Go backend-server
│   ├── Handlers/          # HTTP-endepunkthåndterere
│   ├── Models/            # Datastrukturer
│   ├── Database/          # DB-tilkoblingshåndtering
│   ├── matchmaking/       # Spillparingslogikk
│   ├── config/            # Konfigurasjonsfiler
│   └── DBSchema.sql       # Databaseskjema
├── deploy/                # OpenStack deployment-skript
├── testing/               # Testsuiter
└── docs/                  # Prosjektdokumentasjon
```

### Teknologistakk

- **Klient**: Godot 4.5 (GDScript), Android SDK
- **Server**: Go 1.25, net/http, WebSocket (nhooyr.io/websocket)
- **Database**: PostgreSQL 16
- **Infrastruktur**: Docker, Docker Compose, HAProxy
- **Cloud**: OpenStack (NTNU-infrastruktur)

## Utvikling

### Backend-utvikling

```bash
cd backend

# Formater kode
go fmt ./...

# Kjør linter
go vet ./...

# Bygg binær
go build -o reflexrush-api main.go
```

### Godot-utvikling

- Hovedscene: `app/game.tscn`
- Autoloads håndterer global tilstand (`MatchContext`, `Settings`, `Globals`)
- Bruk `res://`-protokoll for alle ressursstier
- Følg GDScript-stilguide: `class_name` på linje 1, signaler bruker preteritum

### Databasemigrasjoner

Skjema er i `backend/DBSchema.sql`. Bruk endringer manuelt:

```bash
psql -U postgres -d reflexrush -f DBSchema.sql
```

## Testing

### Enhetstester (Go)

```bash
cd backend
go test ./... -cover

# Med detaljert output
go test ./... -v

# Spesifikk mappe
go test ./Handlers -v

# Tøm test-cache om nødvendig
go clean -testcache

# Dekningsrapport
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

### Integrasjonstester (Python)

```bash
# Installer avhengigheter
pip install requests

# Kjør integrasjonstester
python testing/integration_test.py http://localhost:8080
```

### Stresstester (Python)

Lasttesting-verktøy som simulerer samtidige virtuelle brukere for å måle backend-ytelse under belastning.

```bash
# Installer avhengigheter
pip install aiohttp websockets

python testing/stress_test.py http://localhost:8080 --users <num_users> --duration <test_duration> --ramp <> [--ws|--verbose]
```

Se [`testing/TESTING.md`](testing/TESTING.md) for omfattende testdokumentasjon.

## Deployment

### Lokal Deployment (Docker Compose)

```bash
cd backend
docker-compose up -d

# Vis logger
docker-compose logs -f

# Stopp tjenester
docker-compose down
```

### OpenStack Deployment

Komplett deployment til OpenStack cloud-infrastruktur:

```bash
cd deploy

# Konfigurer miljø
cp config.sh.example config.sh
# Rediger config.sh med dine OpenStack-innstillinger

# Opprett instanser
./create-instances.sh

# Første deployment
./deploy.sh

# Oppdater kjørende instanser når kodebasen endres (krever git pull for å hente siste endringer)
./update.sh

# Opprydding
./delete-instances.sh
```

Se [`deploy/README-DEPLOYMENT.md`](deploy/README-DEPLOYMENT.md) for detaljerte deployment-instruksjoner.

## API-dokumentasjon

Interaktiv API-dokumentasjon er tilgjengelig når backend kjører:

**Scalar UI**: http://localhost:8080/docs

### Hovedendepunkter

| Endepunkt | Metode | Beskrivelse |
|----------|--------|-------------|
| `/health` | GET | Statussjekk |
| `/v1/users` | POST/GET/PUT/DELETE | Brukerhåndtering |
| `/v1/scores` | POST/GET | Poenginnlevering/henting |
| `/v1/scores/leaderboards/{period}` | GET | Globale ledertavler |
| `/v1/ws/match` | WebSocket | Matchmaking-tilkobling |

## Bidra

Dette er et akademisk prosjekt utviklet for PROG2052 ved NTNU. Bidrag er ikke akseptert for øyeblikket, men du kan gjerne forke prosjektet for egen bruk. Planen er å publisere som åpen kildekode etter fullføring av kurset.

### Utviklingsarbeidsflyt

1. Opprett feature branch fra `main`
2. Gjør endringer i henhold til prosjektkonvensjoner
3. Kjør tester: `go test ./...`
4. Send merge request med beskrivelse
5. Få godkjenning fra teamet før merge

### Kodestil

- **Go**: Følg standard Go-konvensjoner (`go fmt`, `go vet`)
- **GDScript**: Bruk `class_name`, type hints og signalnavn i preteritum
- **Commits**: Beskrivende meldinger på engelsk

## Forfattere

**Gruppe 6 - Ninjareflex**
- Utviklingsteam: PROG2052 H25 Gruppe 6
- Kontakt: nikolos@stud.ntnu.no

Utviklet som en del av Integrasjonsprosjekt (PROG2052) ved Norges teknisk-naturvitenskapelige universitet (NTNU).

## Lisens

Dette prosjektet er lisensiert under MIT-lisensen - se LICENSE-filen for detaljer.

## Prosjektstatus

**Status**: Aktiv utvikling (Akademisk prosjekt - Høst 2025)

Dette prosjektet er under aktiv utvikling som en del av PROG2052-emnet. Utviklingen kan avsluttes ved slutten av det akademiske semesteret.

## Tilleggsdokumentasjon
- **Installasjonsguide**: [`docs/INSTALLATION.md`](docs/INSTALLATION.md)
- **Testguide**: [`testing/TESTING.md`](testing/TESTING.md)
- **Deployment-guide**: [`deploy/README-DEPLOYMENT.md`](deploy/README-DEPLOYMENT.md)

---

**Laget av NTNU-studenter**
