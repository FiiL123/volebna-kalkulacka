# Policy Vote Pilot

- Status: approved
- Approval date: 2026-12-01
- Date: 2026-12-01
- Project: volebna-kalkulacka

## Problem

The pilot lets participants choose proposals from the 2023 Slovak parliamentary election before they see who made each proposal. Each participant can see how the proposals they chose divide their vote among the electoral lists. The public results show how the pilot's seat distribution differs from the official 2023 distribution.

## Terms

- **Electoral list** means one party, movement, or registered coalition on the 2023 ballot.
- **Proposal option** means one policy proposal or a group of almost identical proposals.
- **Submission** means a completed questionnaire that the participant sends to the pilot.

## Functional requirements

| ID | Requirement | Verification |
| --- | --- | --- |
| FR-1 | The pilot shall select the ten electoral lists with the highest official vote counts in 2023. | Compare the initial list with the official vote counts. |
| FR-2 | If an electoral list has no verifiable manifesto, the pilot shall omit that list from the questionnaire. | Check that the pilot uses no substitute list for each omitted list. |
| FR-3 | The pilot shall publish the reason for each omission from the initial list. | Check that the methodology identifies each omitted list and gives the reason. |
| FR-4 | The pilot shall present the same eight questions to each participant. | Open the questionnaire in two browsers and compare the questions. |
| FR-5 | Each question shall have documented proposals from at least three electoral lists. | Count the distinct lists in the source records for each question. |
| FR-6 | Each question shall have at least three proposal options after the editor combines almost identical proposals. | Count the proposal options for each question. Exclude “None of these proposals” from the count. |
| FR-7 | The editor shall retain a short manifesto excerpt and a source link for each electoral list behind a proposal option. | Compare each option with its source records. |
| FR-8 | The questionnaire shall show one choice for each proposal option and a “None of these proposals” choice for every question. | Inspect the choices for all eight questions. |
| FR-9 | The questionnaire shall require exactly one choice for each question before completion. | Try to select two choices on one question. Try to complete the questionnaire with a blank answer. |
| FR-10 | The questionnaire shall hide the authors of the proposal options until completion. | Inspect all eight questions before completion. |
| FR-11 | WHEN the participant completes the questionnaire, THE SYSTEM SHALL show the participant's vote share for each electoral list that received a share. | Complete a questionnaire with known answers and compare the shares with the scoring example. |
| FR-12 | WHEN the participant completes the questionnaire, THE SYSTEM SHALL let the participant review all proposal options with their authors, excerpts, and source links. | Review both selected and unselected options after completion. |
| FR-13 | The personal result shall be available without a submission. | Complete the questionnaire and decline to send it. Verify that the personal result remains available. |
| FR-14 | The system shall send the answers only after the participant gives explicit consent to contribute to the public results. | Monitor network requests before and after consent. |
| FR-15 | The system shall count a submission only once, including when a request is retried. | Send the same submission twice and check the totals. |
| FR-16 | The pilot shall prevent a second contribution through the normal questionnaire flow in the same browser profile. | Submit once, reload the site, and complete the questionnaire again. Verify that the personal result remains available. |
| FR-17 | The pilot shall provide a public results page that visitors can open without completing the questionnaire. | Open the results page in a new browser profile. |
| FR-18 | The results page shall show pilot question results after the pilot receives five submissions. | Verify that four submissions produce a waiting state and that the fifth makes the question results visible. |
| FR-19 | For each question, the results page shall show the count and share for each choice. | Compare each count and share with the submitted answers. Include “None of these proposals.” |
| FR-20 | The public question results shall omit the authors of the proposal options. | Inspect the public results for all eight questions. |
| FR-21 | The results page shall show the simulated seats by electoral list next to the official 2023 seats by electoral list. | Verify both distributions against their respective data. Include official results for lists outside the questionnaire. |
| FR-22 | The results page shall show a simulation after the pilot receives five submissions that contribute a vote. | Check the transition from four to five votes. Check that submissions with zero votes do not trigger the simulation. |
| FR-23 | The results page shall show the number of submissions and the number of votes that contribute to the simulation. | Submit one questionnaire with only “None of these proposals” answers. Verify that the submission count alone increases. |
| FR-24 | The results page shall identify the simulation as a result of pilot submissions. | Check the label next to the simulated distribution. |

## Scoring

- **FR-25.** Each completed questionnaire with at least one proposal option selected shall have a total weight of one vote.
- **FR-26.** The system shall divide that vote equally among the selected proposal options.
- **FR-27.** The system shall divide the share of a proposal option equally among all electoral lists behind that option.
- **FR-28.** A completed questionnaire with only “None of these proposals” answers shall contribute zero votes. The personal result shall show that no electoral list received a share.
- **FR-29.** The simulation shall use the sum of the vote shares from submitted questionnaires.

For example, a participant selects four proposal options and selects “None of these proposals” four times. Each selected proposal option has a weight of 25%. A proposal option from two electoral lists gives 12.5% to each list.

## Seat simulation

- **FR-30.** The simulation shall assign 150 seats among electoral lists. It shall use the 2023 electoral thresholds and seat allocation rules as its basis.
- **FR-31.** The simulation shall use the exact quotient of qualifying votes divided by 151 as its electoral quota. This keeps the quota positive for small samples.
- **FR-32.** The simulation shall use 2023 ballot order to settle ties that remain after the comparison of vote totals. The methodology shall explain this rule.

For the simulation, a share at the threshold qualifies. If no electoral list qualifies, the simulation shall apply the threshold reductions in section 67. The simulation shall use the rules for remainders in section 68 to reach 150 seats. The simulation assigns seats to electoral lists and does not model candidate counts.

For verification with official integer vote counts, use the whole-number electoral quota from section 68. Compare the resulting seats with the official seat distribution.

## Visual design

- **FR-33.** The pilot shall use a visual style inspired by Žltá stopa. Use warm off-white backgrounds, dark text, yellow accents, bold headings, and clear data labels.
- **FR-34.** The pilot shall use the same visual style for the questionnaire, the personal result, and the public results. Use a layout specific to each task.

The pilot has its own identity. Future inclusion in Žltá stopa is a project goal. The visual reference does not set the choice of technology.

## Constraints

- The pilot shall use Slovak for all participant-facing text.
- The pilot shall provide access without an account or an invitation.
- The browser shall calculate the personal result locally.
- The submission shall contain only the answers and data necessary to count the submission once. The pilot shall publish only totals.
- The pilot shall tell the participant what it sends, why it sends it, and how to withdraw consent. The notice shall appear before the participant gives consent.
- If a participant withdraws consent, the pilot shall remove that submission from future public totals.
- The editor shall preserve amounts, dates, and conditions that affect the meaning of each proposal. The editor shall use comparable wording and detail across each question.
- Codex shall prepare the eight questions and verify each proposal option against its source.
- Freeze the eight questions when the pilot starts. This keeps the submissions comparable.

## Non-goals

- NG-1. Support for elections other than the 2023 Slovak parliamentary election.
- NG-2. Access control for the invited pilot group.
- NG-3. Assignment of seats to individual candidates.
- NG-4. A recommendation that tells the participant which electoral list to vote for.
- NG-5. A requirement for the pilot results to differ from the official 2023 results.
- NG-6. A separate question about which electoral list the participant would vote for.
- NG-7. The final-version results restriction. The final version should show shared results only after questionnaire completion.
- NG-8. Publication in the Žltá stopa project catalog.

## Acceptance criteria

- [ ] **AC-1 (FR-1 to FR-7).** Check the first ten electoral lists against the official results. Verify each omission and the source records for all eight questions.
- [ ] **AC-2 (FR-8 to FR-12).** Complete the eight questions. Verify that the questionnaire requires one choice per question and reveals all authors and sources after completion.
- [ ] **AC-3 (FR-11, FR-25 to FR-29).** Use the scoring example. Verify the 25% option shares, both 12.5% list shares, and the total vote weight of one.
- [ ] **AC-4 (FR-13 to FR-16).** Decline consent and verify that the personal result remains visible and the totals do not change. Give consent in a new completion. Retry the submission and verify that it counts once. Complete the questionnaire again in the same browser and verify that it cannot contribute a second time. Withdraw consent and verify that the submission no longer contributes to the totals.
- [ ] **AC-5 (FR-17 to FR-24, FR-28).** Open the public results before and after the fifth submission. Verify the visibility threshold, counts, shares, and official comparison. Check that five submissions with zero votes show question results only. Add five submissions with votes and verify that the simulation appears.
- [ ] **AC-6 (FR-29 to FR-32).** Calculate the simulation with a small sample. Verify that it assigns 150 seats and gives the same result each time for the same input.
- [ ] **AC-7 (FR-30).** Calculate the 2023 result from the official vote counts with the statutory quota. Verify the seat count for each electoral list against the official distribution.
- [ ] **AC-8 (FR-33, FR-34).** Review the questionnaire and both results pages on mobile and desktop. Verify the specified colors, heading hierarchy, and clear data labels.

## Decisions

| No. | Decision | Alternative | Reason |
| --- | --- | --- | --- |
| 1 | Use the official 2023 seat distribution as the comparison. | Ask pilot participants how they would vote for a list. | The user chose the official comparison. |
| 2 | Start with the ten highest-ranked electoral lists. | Start with fifteen electoral lists. | The user chose ten for the pilot. |
| 3 | Require eight answers. Offer “None of these proposals” for each question. | Let participants skip questions. | The user chose eight mandatory questions. |
| 4 | Split the vote among proposal options. Count “None of these proposals” only in question results. | Leave part of a vote unassigned. | Each participant who supports a proposal contributes one vote. |
| 5 | Request consent after the personal result. | Submit automatically. | A submission identifier and a request timestamp do not establish anonymity. |
| 6 | Show question results at five submissions. Show the simulation at five votes. Hide proposal authors on the public results page. | Show results from the first submission or show proposal authors publicly. | The user accepted a minimum and delegated the page layout decision. |
| 7 | Prevent repeat contributions in the same browser profile. | Prevent retries only. | The user allowed a browser-level limit. |
| 8 | Use Žltá stopa as the visual reference. | Choose a visual style without that reference. | The user wants the pilot to fit the project catalog in the future. |

## Sources

- [Official 2023 vote counts](https://volby.statistics.sk/nrsr/nrsr2023/sk/vysledky_hlasovania_strany.html)
- [Official 2023 seat distribution](https://volby.statistics.sk/nrsr/nrsr2023/sk/mandaty_strany.html)
- [2023 election law, sections 66 to 68](https://static.slov-lex.sk/static/SK/ZZ/2014/180/20230604.print.html#paragraf-66)
- [GDPR, recital 26 and articles 7 and 9](https://eur-lex.europa.eu/eli/reg/2016/679/oj)
- [Žltá stopa home page](https://zltastopa.sk/)
- [Žltá stopa design tokens](https://github.com/zltastopa/zltastopa.sk/blob/main/assets/home/tokens.css)
