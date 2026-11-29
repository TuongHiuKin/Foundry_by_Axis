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

test('author and tester reply to each other under a feedback', async ({ browser }) => {
  const title = `Reply target ${Date.now()}`
  const authorPage = await browser.newPage()
  await register(authorPage, 'Tac gia', uniqueEmail('author'))
  await createProduct(authorPage, title, 'Can gop y')
  const productUrl = authorPage.url()

  const testerPage = await browser.newPage()
  await register(testerPage, 'Nguoi thu', uniqueEmail('tester'))
  await testerPage.goto(productUrl)
  await testerPage.getByPlaceholder('Bạn thấy sản phẩm thế nào?').fill('Nut dang nhap kho thay')
  await testerPage.getByRole('button', { name: 'Gửi góp ý' }).click()
  await expect(testerPage.getByText('Nut dang nhap kho thay')).toBeVisible()

  await authorPage.reload()
  await authorPage.getByLabel('Trả lời góp ý của Nguoi thu').fill('Cam on, minh se doi mau nut')
  await authorPage.getByRole('button', { name: 'Trả lời' }).click()
  await expect(authorPage.getByText('Cam on, minh se doi mau nut')).toBeVisible()
  await expect(authorPage.getByText('Tác giả', { exact: true })).toBeVisible()

  await testerPage.reload()
  await testerPage.getByLabel('Trả lời góp ý của Nguoi thu').fill('Mau cam la on')
  await testerPage.getByRole('button', { name: 'Trả lời' }).click()
  await expect(testerPage.getByText('Mau cam la on')).toBeVisible()
  await authorPage.close()
  await testerPage.close()
})

test('author marks a feedback as fixed', async ({ browser }) => {
  const title = `Status target ${Date.now()}`
  const authorPage = await browser.newPage()
  await register(authorPage, 'Tac gia', uniqueEmail('author'))
  await createProduct(authorPage, title, 'Can gop y')
  const productUrl = authorPage.url()

  const testerPage = await browser.newPage()
  await register(testerPage, 'Nguoi thu', uniqueEmail('tester'))
  await testerPage.goto(productUrl)
  await testerPage.getByPlaceholder('Bạn thấy sản phẩm thế nào?').fill('Trang tai cham')
  await testerPage.getByRole('button', { name: 'Gửi góp ý' }).click()
  await expect(testerPage.locator('.status')).toHaveText('Mới')

  await authorPage.reload()
  await authorPage.getByLabel('Trạng thái góp ý của Nguoi thu').selectOption('done')
  await expect(authorPage.getByText('Tác giả đã xử lý 1/1 góp ý')).toBeVisible()

  await testerPage.reload()
  await expect(testerPage.locator('.status')).toHaveText('Đã sửa')
  await expect(testerPage.getByLabel('Trạng thái góp ý của Nguoi thu')).toHaveCount(0)
  await authorPage.close()
  await testerPage.close()
})
