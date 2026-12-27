import { describe, expect, it } from 'vitest';
import { hasOptinLink, OPTIN_STARTER_HTML, OPTIN_STARTER_VISUAL } from './optinTemplate';

describe('hasOptinLink', () => {
  it('finds the confirmation link tag', () => {
    expect(hasOptinLink('<a href="{{ OptinURL }}">x</a>')).toBe(true);
    expect(hasOptinLink('{{-OptinURL-}}')).toBe(true);
  });

  it("doesn't count the words alone", () => {
    expect(hasOptinLink('<p>OptinURL</p>')).toBe(false);
    expect(hasOptinLink(null)).toBe(false);
  });
});

describe('the starters', () => {
  it('can be saved as they are', () => {
    expect(hasOptinLink(OPTIN_STARTER_HTML)).toBe(true);
    expect(hasOptinLink(OPTIN_STARTER_VISUAL)).toBe(true);
  });

  it('the visual one lists every block it has', () => {
    const { root, ...blocks } = JSON.parse(OPTIN_STARTER_VISUAL);
    expect(root.data.childrenIds).toEqual(Object.keys(blocks));
  });
});
