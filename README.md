# Voľba návrhov

Čo by sa zmenilo, keby sme v parlamentných voľbách vyberali konkrétne návrhy? **Voľba návrhov** je pilotná volebná kalkulačka založená na volebných programoch a ďalších dobových verejných návrhoch desiatich najúspešnejších kandidátok vo voľbách do NR SR v roku 2023.

## Ako funguje

1. V pätnástich otázkach si vyberiete po jednom návrhu alebo možnosť „Žiadny z návrhov“. Mená autorov sa zobrazia po dokončení.
2. Váš hlas sa rozdelí rovnomerne medzi vybrané návrhy. Pri spoločnom návrhu sa jeho podiel rozdelí medzi autorov. Prehliadač vypočíta osobný výsledok a zobrazí zdroje ku všetkým možnostiam.
3. So súhlasom sa odpovede započítajú do verejných súhrnov. Rozdelenie odpovedí sa zobrazí po piatich dotazníkoch. Simulácia 150 mandátov sa zobrazí po prvom hlase s aspoň jedným vybraným návrhom.

Do pilotu sa zapájajú dobrovoľní návštevníci. Výsledok závisí aj od výberu tém a možností.

## Ukážky

**Dotazník**

![Otázka o dostupnosti bývania s anonymnými návrhmi z volebných programov](docs/screenshots/dotaznik.png)

**Osobný výsledok**

![Rozdelenie jedného hlasu medzi kandidátky podľa vybraných návrhov](docs/screenshots/osobny-vysledok.png)

**Porovnanie mandátov**

Simulácia na snímke používa ukážkové odpovede. Stĺpec „Voľby 2023“ uvádza skutočné mandáty.

![Oficiálne mandáty z roku 2023 vedľa simulácie z ukážkových odpovedí](docs/screenshots/porovnanie-mandatov.png)

## Lokálne spustenie

Potrebujete Go 1.26 alebo novší a Node.js 22.12 alebo novší.

```sh
npm --prefix web ci
npm --prefix web run build
go run ./cmd/pilot
```

[Dotazník](http://127.0.0.1:3000/) a [verejné výsledky](http://127.0.0.1:3000/vysledky) obsluhuje jeden server. Go backend používa Gin a ukladá odoslané odpovede do lokálnej databázy SQLite. Frontend je v Reacte a TypeScripte a zostavuje sa cez Vite.

## Spustenie cez Docker Compose

GitHub Actions po každom pushi do vetvy `main` zverejní obraz `ghcr.io/fiil123/volebna-kalkulacka` pre Linux na AMD64 a ARM64 so značkami `latest` a `sha-<commit>`. Po prvom zverejnení nastavte viditeľnosť balíka na **Public** v nastaveniach GitHub Packages. Potom sa dá stiahnuť bez prihlásenia.

```sh
docker compose pull
docker compose up -d
```

Aplikácia je dostupná na [127.0.0.1:3000](http://127.0.0.1:3000/). V súbore `.env` môžete nastaviť `PILOT_BIND_ADDRESS`, `PILOT_PORT` alebo `PILOT_IMAGE_TAG`. Databáza SQLite sa uchováva vo zväzku `pilot-data` aj po výmene kontajnera. Na aktualizáciu zopakujte oba príkazy.

## Overenie

```sh
go test -race ./...
npm --prefix web test
npm --prefix web run typecheck
```

Testy Go a TypeScriptu používajú rovnaké príklady na kontrolu bodovania. Samostatný test porovnáva výpočet mandátov s oficiálnym výsledkom volieb 2023.

[Otázky a odkazy na programy](data/questionnaire-2023.json) · [Špecifikácia pilotu](specs/policy-vote-pilot/spec.md) · [Oficiálne mandáty 2023](https://volby.statistics.sk/nrsr/nrsr2023/sk/mandaty_strany.html)
