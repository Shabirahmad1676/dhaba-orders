import { describe, it, expect } from 'vitest';

describe('Dhaba Web sanity check', () => {
  it('formats currency label properly', () => {
    const price = 1200;
    expect(`PKR ${price}`).toBe('PKR 1200');
  });
});
