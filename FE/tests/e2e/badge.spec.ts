import { expect, test } from '@playwright/test'
import { createProduct, register, uniqueEmail } from './helpers'

test('author sees embed badge snippets that point back to the product', async ({ page }) => {
  const title = `Badge ${Date.now()}`
  await register(page, 'Author', uniqueEmail('badge'))
  await createProduct(page, title, 'Co huy hieu')
  const productUrl = page.url()
  const id = productUrl.split('/').pop()

  await expect(page.getByRole('heading', { name: 'Huy hiệu nhúng' })).toBeVisible()
  const markdown = page.getByRole('textbox', { name: 'Mã nhúng Markdown' })
  await expect(markdown).toHaveValue(`[![Featured on Foundry](${new URL(productUrl).origin}/api/products/${id}/badge.svg)](${productUrl})`)

  const res = await page.request.get(`/api/products/${id}/badge.svg`)
  expect(res.status()).toBe(200)
  expect(res.headers()['content-type']).toContain('image/svg+xml')
  expect(await res.text()).toContain('Featured on Foundry')
})

test('visitors do not see the embed panel', async ({ browser }) => {
  const authorPage = await browser.newPage()
  await register(authorPage, 'Author', uniqueEmail('badge-author'))
  await createProduct(authorPage, `Badge visitor ${Date.now()}`, 'Mo ta')
  const productUrl = authorPage.url()
  await authorPage.close()

  const page = await browser.newPage()
  await page.goto(productUrl)
  await expect(page.getByRole('heading', { level: 1 })).toBeVisible()
  await expect(page.getByRole('heading', { name: 'Huy hiệu nhúng' })).toHaveCount(0)
  await page.close()
})
