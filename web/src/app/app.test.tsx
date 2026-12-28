import { render, screen } from '@testing-library/react'
import { expect, test } from 'vitest'

import { App } from '@/app/app'

test('shows the home page', async () => {
  window.history.pushState({}, '', '/')
  render(<App />)
  expect(
    await screen.findByRole('heading', { name: 'Torrents' }),
  ).toBeInTheDocument()
})

test('shows a not found page for unknown addresses', async () => {
  window.history.pushState({}, '', '/nope')
  render(<App />)
  expect(
    await screen.findByRole('heading', { name: 'Page not found' }),
  ).toBeInTheDocument()
})

test.each([
  ['/settings', 'Settings'],
  ['/help', 'Help'],
])('shows the %s page', async (path, title) => {
  window.history.pushState({}, '', path);
  render(<App />);
  expect(
    await screen.findByRole('heading', { name: title }),
  ).toBeInTheDocument();
});
