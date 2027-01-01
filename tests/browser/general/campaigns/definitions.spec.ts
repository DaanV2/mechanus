import { expect, test } from "../../../lib/fixtures";
import { Campaign } from "../../../lib/api/campaigns";
import { User } from "../../../lib/users/create";
import { login } from "../../../lib/users/login";

test.describe("bars and conditions of a campaign", { tag: ["@campaigns"] }, () => {
  test("a GM defines them, and they are kept", async ({ page, admin }) => {
    const campaign = await Campaign.create(admin);

    await login(page, User.createAdmin());
    await page.goto(`/campaigns/view/?id=${campaign.id}`);
    const form = page.getByRole("form", { name: "Bars and conditions" });

    await test.step("by adding a bar and a condition", async () => {
      await form.getByRole("button", { name: "Add bar" }).click();
      await form.getByRole("textbox", { name: "Bar name" }).fill("Mana");
      await form.getByRole("button", { name: "Add condition" }).click();
      await form.getByRole("textbox", { name: "Condition name" }).fill("Asleep");
      await form.getByRole("combobox", { name: "Icon" }).selectOption("sleep");
      await form.getByRole("button", { name: "Save bars and conditions" }).click();
      await expect(form.getByRole("status")).toHaveText("Bars and conditions saved");
    });

    await test.step("by seeing them again after a reload", async () => {
      await page.reload();
      await expect(form.getByRole("textbox", { name: "Bar name" })).toHaveValue("Mana");
      await expect(form.getByRole("textbox", { name: "Condition name" })).toHaveValue("Asleep");
      await expect(form.getByRole("combobox", { name: "Icon" })).toHaveValue("sleep");
    });
  });
});
