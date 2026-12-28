// @vitest-environment jsdom
import { render, screen } from '@testing-library/react';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { expect, it } from 'vitest';

import { AccountLayout } from './account-layout';

it('keeps narrow account navigation scrollable within its grid track', () => {
  render(
    <MemoryRouter initialEntries={['/account/addresses']}>
      <Routes>
        <Route path="/account" element={<AccountLayout />}>
          <Route path="addresses" element={<h1>Saved addresses</h1>} />
        </Route>
      </Routes>
    </MemoryRouter>,
  );

  const nav = screen.getByRole('navigation', { name: 'Account navigation' });
  // The flex links cannot shrink. A grid item with the default minimum
  // width would expand the document instead of letting this nav scroll.
  expect(nav.closest('aside')?.classList.contains('min-w-0')).toBe(true);
  expect(nav.classList.contains('overflow-x-auto')).toBe(true);
  expect(screen.getByRole('link', { name: 'Addresses' }).getAttribute('aria-current')).toBe('page');
  expect(screen.getByRole('heading').textContent).toBe('Saved addresses');
});
