export type Option = { id: string; text: string };
export type Question = { id: string; topic: string; title: string; options: Option[] };
export type QuestionSet = { version: string; questions: Question[] };
export type Source = { list: string; url: string; location: string; excerpt: string };
export type RevealedOption = Option & { sources: Source[] };
export type AuthoredQuestion = Omit<Question, 'options'> & { options: RevealedOption[] };
export type Reveal = { version: string; names: Record<string, string>; questions: AuthoredQuestion[] };

export type ChoiceResult = Option & { count: number; share: number; authors?: string[] };
export type QuestionResult = Omit<Question, 'options'> & { choices: ChoiceResult[] };
export type SeatResult = { id: string; name: string; official: number; simulated?: number };
export type Manifesto = { list: string; url?: string; omission?: string };
export type PublicResults = {
  results: {
    submissions: number;
    contributing: number;
    minimum: number;
    questions?: QuestionResult[];
    seats: SeatResult[];
  };
  manifestos: Manifesto[];
  names: Record<string, string>;
  voteSource: string;
  seatSource: string;
  lawSource: string;
};

export class ApiError extends Error {
  constructor(public readonly code: string) { super(code); }
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch('/api/' + path, init);
  if (!response.ok) {
    const body = await response.json().catch(() => null);
    throw new ApiError(body?.error ?? 'unavailable');
  }
  return response.status === 204 ? undefined as T : response.json();
}

function post(path: string, body: object): Promise<void> {
  return request(path, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  });
}

export const fetchQuestions = () => request<QuestionSet>('questions');
export const fetchReveal = () => request<Reveal>('reveal');
export const fetchResults = () => request<PublicResults>('results');

export function submitAnswers(version: string, answers: string[], receipt: string) {
  return post('submissions', { version, answers, receipt, consent: true });
}

export function withdrawContribution(receipt: string) {
  return post('withdrawals', { receipt });
}
