# Policy Vote Pilot Implementation Plan

- From: [Approved specification](spec.md)
- Specification approval date: 2026-12-01
- Status: approved

## Starting point

The project contains the specification only. It has no application, test suite, or Git history. All implementation files in this plan are new.

Use React, strict TypeScript, and Vite for the browser. Use Go, Gin, and SQLite for the server. Serve the built frontend and the API from the same Go process. Use Node.js for the frontend build and tests. [Vite](https://vite.dev/guide/) · [Gin](https://gin-gonic.com/en/docs/)

## Change set

### Phase 1. Election data and calculation

| Change | File and symbol | Work | Requirements |
| --- | --- | --- | --- |
| 1 | `data/election-2023.json` | Record every official electoral list, ballot number, registered coalition size, vote count, and seat count. Record the source links. | FR-1, FR-21, FR-30, FR-32, AC-7 |
| 2 | `data/questionnaire-2023.json` | Record the ten electoral lists in vote order. Record manifesto status and omission reasons. Add eight questions with option IDs, text, and manifesto source records. | FR-1 to FR-8, FR-12, AC-1 |
| 3 | `internal/election/questionnaire.go`: `ValidateQuestionnaire`, `ValidateAnswers`, `PublicQuestions` | Check the ranking, eligible lists, question count, distinct proposals, and source records. Require one known choice per question. Return questions without authors or sources. | FR-1 to FR-10, FR-12, FR-14, AC-1, AC-2 |
| 4 | `internal/election/score.go`: `VoteUnits`, `ScoreAnswers`<br>`web/src/score.ts`: `VOTE_UNITS`, `scoreAnswers` | Use 2,116,800 integer units for one vote. Divide units equally among selected proposals and then among their electoral lists. Return zero units for all-none answers. | FR-11, FR-25 to FR-29, AC-3 |
| 5 | `internal/election/seats.go`: `AllocateSeats`, `findQualifyingLists`, `allocateByRemainder` | Apply thresholds using each electoral list's registered type. Use exact arithmetic for vote and remainder comparisons. Support the statutory quota for the official verification case. | FR-21, FR-29 to FR-32, AC-6, AC-7 |
| 6 | `go.mod`, `go.sum`, `web/package.json`, `web/package-lock.json`, `web/tsconfig.json`, `testdata/scoring-cases.json`<br>`internal/election/questionnaire_test.go`, `score_test.go`, `seats_test.go`<br>`web/src/score.test.ts` | Set up the Go module and frontend test scripts. Run both score functions on the same fixtures. Check questionnaire rules and seat allocation. | FR-1 to FR-12, FR-25 to FR-32, AC-1, AC-2, AC-3, AC-6, AC-7 |

Read the same JSON scoring fixtures in Go and Vitest. Include shared proposals, repeated support for a list, all-none answers, and one selected proposal. Compare exact vote units before display rounding.

Use the official counts to rank the ten lists before any omissions. Use official party manifestos or verifiable archived copies. Record a page number or section with each excerpt when available.

Find topics with proposals from three or more electoral lists. Keep three or more options after combining almost identical proposals. Use comparable wording and retain amounts, dates, and conditions that change the proposal. Review each option against its excerpts. Freeze the resulting questionnaire version when the pilot starts.

For the simulation, apply the 5%, 7%, and 10% thresholds at equality. Reduce them under section 67 if no list qualifies. Compare exact remainders first, vote totals second, and ballot numbers last.

### Phase 2. Questionnaire and personal result

| Change | File and symbol | Work | Requirements |
| --- | --- | --- | --- |
| 7 | `cmd/pilot/main.go`: `main`<br>`internal/httpapi/router.go`: `NewRouter`, `handleQuestions`, `handleReveal`<br>`web/vite.config.ts`, `web/package.json` | Add Gin and React to the existing manifests. Add type checks and build scripts. Route the questionnaire, public results, static assets, and initial API requests. | FR-4, FR-8 to FR-13, FR-17, AC-2 |
| 8 | `web/index.html`<br>`web/src/main.tsx`: `App`<br>`web/src/api.ts`: `fetchQuestions`, `fetchReveal`<br>`web/src/Questionnaire.tsx`: `Questionnaire`, `PersonalResult`, `SourceReview` | Show one radio group per question. Request the reveal at completion without sending answers. Calculate and show the personal result locally. | FR-4, FR-8 to FR-14, FR-25 to FR-28, FR-33, FR-34, AC-2, AC-3, AC-8 |
| 9 | `web/src/styles.css` | Use warm off-white, dark text, yellow accents, and bold headings. Adapt all pages to narrow screens. Give controls visible focus and show data labels in text. | FR-33, FR-34, AC-8 |

Keep the answers in browser memory until consent. Keep the authors out of the initial page and public question payload. Offer the source review after all eight answers are complete.

Use `web/dist` for the production frontend. Serve `index.html` at `/` and `/vysledky`. Use a Vite proxy to reach Gin at `localhost:3000` during development.

### Phase 3. Consent and public results

| Change | File and symbol | Work | Requirements |
| --- | --- | --- | --- |
| 10 | `internal/store/sqlite.go`: `Open`, `SaveSubmission`, `WithdrawSubmission`, `ReadSubmissions`<br>`.gitignore` | Use `database/sql` with `modernc.org/sqlite`. Store the answers and a digest of the random browser receipt. Make the receipt digest unique. Keep local data and build output out of Git. | FR-14 to FR-16, FR-18, FR-19, FR-22, FR-23, FR-29, AC-4, AC-5 |
| 11 | `internal/httpapi/submissions.go`: `handleSubmission`, `handleWithdrawal`<br>`internal/httpapi/results.go`: `handleResults`<br>`internal/election/results.go`: `BuildResults` | Bind the JSON fields to Go types. Validate the choices against the questionnaire. Count active submissions and apply both publication thresholds. | FR-14 to FR-24, FR-29 to FR-32, AC-4 to AC-6 |
| 12 | `web/src/Contribution.tsx`: `Contribution`<br>`web/src/api.ts`: `submitAnswers`, `withdrawContribution`<br>`web/src/receipt.ts`: `getOrCreateReceipt` | Show the consent notice after the personal result. Send answers after an explicit action. Keep the receipt on the device for retries and withdrawal. | FR-13 to FR-16, AC-4 |
| 13 | `web/src/Results.tsx`: `Results`, `QuestionResults`, `SeatComparison`, `Methodology`<br>`web/src/api.ts`: `fetchResults` | Show contribution counts, per-question shares, seat distributions, and the method. Describe omissions, thresholds, vote shares, and tie rules. | FR-3, FR-17 to FR-24, FR-32 to FR-34, AC-5, AC-8 |
| 14 | `internal/httpapi/router_test.go` | Test Gin via `httptest` and an isolated SQLite database. Check consent, retries, withdrawals, thresholds, and the public payload. | FR-13 to FR-24, FR-29, AC-4, AC-5 |

Use `GET /api/questions` for the public questions. Use `GET /api/reveal` for the electoral list mappings and sources. The questionnaire browser requests the reveal at completion.

Use `POST /api/submissions` with the questionnaire version, eight choice IDs, receipt, and consent flag. Validate every choice on the server. Use one IndexedDB write transaction to read or create the receipt before the first send. Reuse the receipt for retries and across tabs. Reject a different submission for an active receipt.

Use `POST /api/withdrawals` with the receipt in the request body. Remove answers in one transaction. Keep only the receipt digest and withdrawal state to prevent retries from restoring withdrawn answers.

Use `GET /api/results` for public totals and the official comparison. Return no raw submissions, receipt data, or links between authors and proposal options. Use uncached responses so a withdrawal affects the next results request.

Use the SQLite driver through Go’s standard database interface. [modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite)

Do not store IP addresses, individual submission timestamps, or user agents in the database. Do not log request bodies or receipts. Explain that clearing browser storage can remove access to the receipt. The browser limit applies to a browser profile.

## Traceability

| Requirement | Changes | Verification |
| --- | --- | --- |
| FR-1 | 1, 2, 3, 6 | V1 and V2. Compare the ten-list ranking with official counts. |
| FR-2 | 2, 3, 6 | V1 and V2. Omit a list with no verifiable manifesto and check that no list replaces it. |
| FR-3 | 2, 13 | V1 and V7. Compare published reasons with the data records. |
| FR-4 | 2, 3, 7, 8 | V3. Compare eight questions across two browser profiles. |
| FR-5 | 2, 3, 6 | V1 and V2. Count the distinct electoral lists per question. |
| FR-6 | 2, 3, 6 | V1 and V2. Count proposal options after the editor combines duplicates. |
| FR-7 | 2, 3, 6 | V1. Review every source entry against the manifesto. |
| FR-8 | 2, 3, 7, 8 | V3. Compare controls with the proposal options and the all-none choice. |
| FR-9 | 3, 7, 8 | V2 and V3. Reject blank answers, multiple choices, and unknown choices. |
| FR-10 | 3, 7, 8 | V3. Inspect the initial page and public questions before completion. |
| FR-11 | 4, 8 | V2 and V3. Verify the personal vote shares. |
| FR-12 | 2, 3, 7, 8 | V3. Review authors and sources for all proposal options. |
| FR-13 | 7, 8, 12, 14 | V4 and V5. Decline consent and keep access to the personal result. |
| FR-14 | 3, 8, 10, 11, 12, 14 | V4 and V5. Check browser traffic and reject a submission without consent. |
| FR-15 | 10, 11, 12, 14 | V4 and V5. Retry one receipt and check that the totals increase once. |
| FR-16 | 10, 11, 12, 14 | V4 and V5. Repeat the questionnaire in the same profile. |
| FR-17 | 7, 11, 13, 14 | V4 and V7. Open the public results from a new profile. |
| FR-18 | 10, 11, 13, 14 | V4 and V7. Check the transition at five submissions. |
| FR-19 | 10, 11, 13, 14 | V4 and V7. Compare public counts and shares with the controlled submissions. |
| FR-20 | 11, 13, 14 | V4 and V7. Check public content and its payload for author mappings. |
| FR-21 | 1, 5, 11, 13, 14 | V4 and V7. Compare the two seat distributions and check all official electoral lists. |
| FR-22 | 10, 11, 13, 14 | V4 and V7. Check four and five contributing votes. |
| FR-23 | 10, 11, 13, 14 | V4 and V7. Compare submission and contributing vote counts. |
| FR-24 | 11, 13, 14 | V7. Check the pilot simulation label. |
| FR-25 | 4, 6, 8 | V2. Confirm one vote for each questionnaire with a proposal. |
| FR-26 | 4, 6, 8 | V2. Confirm 25% per proposal for four selected proposals. |
| FR-27 | 4, 6, 8 | V2. Confirm 12.5% per list for a proposal with two authors. |
| FR-28 | 4, 6, 8 | V2 and V7. Check zero votes and retain the question totals. |
| FR-29 | 4, 5, 6, 10, 11, 14 | V2 and V4. Compare the summed votes with the simulated input. |
| FR-30 | 1, 5, 6, 11 | V2 and V6. Verify 150 seats and the official 2023 allocation. |
| FR-31 | 5, 6, 11 | V2. Test an exact, positive quota with five votes. |
| FR-32 | 1, 5, 6, 11, 13 | V2 and V7. Verify repeatable ties and inspect the method. |
| FR-33 | 8, 9, 13 | V8. Review the palette, headings, and labels. |
| FR-34 | 8, 9, 13 | V8. Review the three views at mobile and desktop widths. |
| AC-1 | 1, 2, 3, 6, 13 | V1 and V2. |
| AC-2 | 3, 7, 8 | V3. |
| AC-3 | 4, 6, 8, 11 | V2 and V3. |
| AC-4 | 10, 11, 12, 14 | V4 and V5. |
| AC-5 | 10, 11, 13, 14 | V4 and V7. |
| AC-6 | 5, 6, 11 | V2. |
| AC-7 | 1, 5, 6 | V6. |
| AC-8 | 8, 9, 13 | V8. |

## Verification

Run `npm --prefix web ci` before the frontend checks.

1. **V1.** Review the data against the official tables and every cited manifesto. Confirm eight questions meet both minimums.
2. **V2.** Run `go test ./internal/election` and `npm --prefix web test`. Check ranking, score parity, thresholds, remainders, and 150 seats.
3. **V3.** Run `npm --prefix web run build` and `go run ./cmd/pilot`. Open `http://localhost:3000`. Verify the questionnaire and personal result in two profiles.
4. **V4.** Run `go test ./internal/httpapi`. Check retries, invalid inputs, withdrawal, and aggregate visibility.
5. **V5.** Inspect network traffic with the browser developer tools. Decline consent, then test consent, repeated completion, and withdrawal in a separate completion.
6. **V6.** Run `go test ./internal/election -run TestOfficial2023Allocation`. Compare each electoral list with the official seat counts.
7. **V7.** Open `/vysledky` in a fresh profile. Test four and five submissions, then four and five contributing votes. Check the comparison and methodology.
8. **V8.** Review all views at 390 px and 1280 px. Tab through controls and check visible focus and graph labels.

Run `go test -race ./...`, `npm --prefix web test`, and `npm --prefix web run typecheck` for the final checks. Repeat the browser checks against the production build. Use test submissions in a separate database.

## Sequencing and checkpoints

1. Prepare the final questionnaire text and finish the election calculation. Run V1, V2, and V6. This is the first runnable checkpoint.
2. Finish phase 2 after the questionnaire passes source review. Run V3 and the questionnaire portion of V8.
3. Finish phase 3 before inviting participants. Run V4, V5, V7, and all of V8. Repeat the complete verification.
4. Keep each verified phase as a separate checkpoint. Preserve the active database when rolling back application files.

## Risks

- An archive can omit a manifesto. Record the omission. If fewer than eight questions qualify, report the gap before release.
- Small samples can give unstable seat distributions. Label the simulation and show both sample counts.
- The Go and TypeScript score functions can diverge. Run both against the same fixtures before each release.
- Retried submissions can arrive after withdrawal. Keep the withdrawn receipt digest and reject attempts to reuse it.
- Browser storage can be cleared or isolated. Describe the browser limit as a limit on the normal questionnaire flow.
- Hosting can retain request metadata. Check request logging and backup behavior before the public pilot.

## Scope audit

All 14 changes map to an FR or AC. The traceability table covers all 34 FRs and all eight ACs. There are no existing regression guards.

The pilot covers the 2023 election only. Participant access is public. The pilot makes no voting recommendation and assigns seats to electoral lists. It does not collect a separate party preference. The official and pilot distributions may match. Public results are available apart from the questionnaire. Publication in the Žltá stopa catalog remains a future project goal.

The change set uses one Go service, one frontend build, and one SQLite database. Both score functions use the same test data. Each file supports a requirement or its verification.
