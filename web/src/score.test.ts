import { describe, expect, it } from 'vitest';
import fixture from '../../testdata/scoring-cases.json';
import { scoreAnswers } from './score';

describe('shared scoring fixtures', () => {
  for (const test of fixture.cases) {
    it(test.name, () => {
      expect(scoreAnswers(fixture.questions, test.answers)).toEqual(test.want);
    });
  }
});
