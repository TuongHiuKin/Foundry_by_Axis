import { expect, test } from '@playwright/test'
import { createProduct, register, uniqueEmail } from './helpers'

test('user upvotes a product and can take the vote back', async ({ page }) => {
  const title = `Vote target ${Date.now()}`
  await register(page, 'Voter', uniqueEmail('voter'))
  await createProduct(page, title, 'San pham de vote')

  await page.getByRole('button', { name: 'Vote', exact: true }).click()
  await expect(page.getByRole('button', { name: 'Bỏ vote' })).toHaveText('▲ 1')
  await page.getByRole('button', { name: 'Bỏ vote' }).click()
  await expect(page.getByRole('button', { name: 'Vote', exact: true })).toHaveText('▲ 0')
})
