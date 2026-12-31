# Grow

A Coleman-inspired market garden record book for intensive beds, succession planting and winter harvests.

This repository is one domain of [buckysoap](https://buckysoap.xyz): a contract, its templates and its seed
data. There is no application code here; the build service turns the contract into a signed, launchable application.

- **Built with:** [grace](https://github.com/BuckysoapXYZ/grace), the domain's only external reference

## Screenshots

The launched app with its seed data:

| | |
|---|---|
| ![Home](docs/screenshots/home.png) | ![Today on the farm](docs/screenshots/today.png) |
| **Home**: demand, successions and shared work | **Today**: dated tasks for volunteers, with the reason for each |
| ![Succession plan](docs/screenshots/plan.png) | ![Garden map](docs/screenshots/garden.png) |
| **Succession plan**: what the garden has, needs and wants to eat | **Garden map**: beds, daylight and rotation warnings |

### On a phone

| Mobile volunteer work | Mobile garden map |
|---|---|
| ![Today's volunteer work on a phone](docs/screenshots/mobile-today.png) | ![Garden map on a phone](docs/screenshots/mobile-garden.png) |
| **Today**: upcoming volunteer tasks and their context | **Garden**: bed layout, daylight and rotation information |

## Try it on your computer (about 10 minutes, Mac or Linux)

1. Install **Docker Desktop** from https://www.docker.com/products/docker-desktop/ and open it once.
   It runs the app and its database for you; you don't need to learn it.
2. Open **Terminal** and paste:

       curl -fsSL https://raw.githubusercontent.com/BuckysoapXYZ/grace/v1/try.sh | bash -s grow

3. Open http://localhost:8081

To stop it, paste `~/grace/grace launch --down grow`. Your data is kept for next time.

On a phone in your own [Tailscale](https://tailscale.com) network: run `tailscale serve --bg 8081` on the computer, then <!-- export-scan: allow -->
open `https://<computer>.<tailnet>.ts.net` on the phone (a real HTTPS address, so the app also works offline). <!-- export-scan: allow (the reader's own network) -->

## Launch it

You need Docker and [grace](https://github.com/BuckysoapXYZ/grace) (bash, curl, tar, python3, ssh-keygen):

```sh
git clone https://github.com/BuckysoapXYZ/grace
export PATH="$PWD/grace:$PATH"
grace launch ghcr.io/buckysoapxyz/grow:main        # or :vX.Y.Z, or a pull request's :pr-<n>
```

grace checks the release signature (against grace's `keys/release.allowed_signers`) and every file hash before
it starts anything, then runs the domain with its own database and prints the URL (`http://127.0.0.1:8080/`).
`grace launch --down grow` stops it. Releases are also on this repository's Releases page:
`grace launch https://github.com/BuckysoapXYZ/grow/releases/latest`.

## What is here

| Path | What it is |
|---|---|
| `contract/spec.go` | the domain model: records, fields, relationships and every calculation as a checked expression |
| `contract/workflow.go` | the page graph, page values and moves (when present) |
| `ui/` | the HTML templates: the domain's look (`ui/shared/*.xyz`) |
| `data/` | seed data as TSV, loaded into a fresh database |
| `archetype.lock` | the shared frame files this domain uses (restamped by `grace reforge`) |
| `.github/workflows/ci.yml` | calls grace's build workflow: check, lint, build, release |

## Change it

1. Fork this repository and clone your fork next to a clone of grace (`grace/` and `grow/` side by side).
2. `grace check --offline grow` and `grace lint grow` need no token.
3. To build, ask for a token at https://buckysoap.xyz/feedback and add it to your fork as the Actions secret
   `BUCKYSOAP_TOKEN`. A pull request inside your fork then gets an image and a comment with
   `grace launch ghcr.io/<you>/grow:pr-<n>`.
4. Open the pull request here. Pull requests from forks run the offline check and an anonymous lint only; no
   secret is exposed to them.

See grace's [CONTRIBUTING.md](https://github.com/BuckysoapXYZ/grace/blob/main/CONTRIBUTING.md).

## License

Apache-2.0, see [LICENSE](LICENSE). "buckysoap" and "grace" are trademarks; see grace's
[TRADEMARKS.md](https://github.com/BuckysoapXYZ/grace/blob/main/TRADEMARKS.md).
