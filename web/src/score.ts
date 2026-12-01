export const VOTE_UNITS = 2_116_800;

export type ScoringQuestion = {
  options: { id: string; sources: { list: string }[] }[];
};

export function scoreAnswers(questions: ScoringQuestion[], answers: string[]): Record<string, number> {
  if (questions.length !== answers.length) throw new Error('Invalid answer count');
  const chosen = questions.flatMap((question, i) => {
    if (answers[i] === 'none') return [];
    const option = question.options.find(({ id }) => id === answers[i]);
    if (!option) throw new Error('Invalid option');
    return [option];
  });
  const units: Record<string, number> = Object.create(null);
  for (const option of chosen) {
    const share = VOTE_UNITS / (chosen.length * option.sources.length);
    for (const { list } of option.sources) units[list] = (units[list] ?? 0) + share;
  }
  return units;
}

export const formatPercent = new Intl.NumberFormat('sk-SK', {
  style: 'percent',
  maximumFractionDigits: 2,
}).format;
