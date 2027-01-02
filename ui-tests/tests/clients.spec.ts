import { createClientViaUI, expect, loginAsAdmin, openTab, randomMAC, test, uniqueSuffix } from './helpers';

test('create a client, open its detail page and preview its boot menu', async ({ page }) => {
  await loginAsAdmin(page);
  const mac = randomMAC();
  const name = `ui-client-${uniqueSuffix()}`;
  await createClientViaUI(page, mac, name);

  await page.locator('#clients-table tr.row-clickable', { hasText: mac }).first().click();
  await expect(page.locator('#client-detail-tab')).toBeVisible();
  await expect.poll(() => decodeURIComponent(page.url())).toContain(`#clients/${mac}`);
  await expect(page.locator('#client-detail-header')).toContainText(name);
  await expect(page.locator('#client-detail-header')).toContainText(mac);
  await expect(page.locator('#client-detail-overview')).not.toBeEmpty();
  await expect(page.locator('#client-detail-provisioning')).not.toBeEmpty();
  await expect(page.locator('#client-detail-provisioning-extra tbody tr').first().locator('td').last()).toHaveText(/^[a-z][a-z -]*$/i);
  await expect(page.locator('#client-detail-timeline')).not.toBeEmpty();

  await page.locator('#client-detail-actions button', { hasText: 'Preview Menu' }).click();
  await expect(page.locator('#menu-preview-modal')).toBeVisible();
  await expect(page.locator('#menu-preview-script')).toContainText('#!ipxe');
  await expect(page.locator('#menu-preview-summary')).toContainText(mac);
});

test('the client list shows each group on the first visit', async ({ page }) => {
  await loginAsAdmin(page);
  const mac = randomMAC();
  const name = `grp-${uniqueSuffix()}`;
  await page.evaluate(async ({ mac, name }) => {
    const call = async (method: string, path: string, body: object) => {
      const response = await (window as any).authFetch(`/api/${path}`, {
        method, headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body),
      });
      return (await response.json()).data;
    };
    const group = await call('POST', 'client-groups', { name, enabled: true });
    await call('POST', 'clients', { mac_address: mac, name, enabled: true });
    await call('PUT', `clients?mac=${mac}`, { client_group_id: group.id });
  }, { mac, name });
  await page.route('**/api/client-groups', async (route) => {
    await new Promise((resolve) => setTimeout(resolve, 700));
    await route.continue();
  });
  await page.reload();
  await openTab(page, 'clients');
  const row = page.locator('#clients-table tr', { hasText: mac });
  await expect(row.getByRole('cell', { name, exact: true })).toHaveCount(2);
});
