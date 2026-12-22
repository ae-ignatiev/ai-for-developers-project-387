import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { writeFile } from "node:fs/promises";
import { waitForHealth } from "./smoke-health.mjs";

const [, , container, configPath] = process.argv;
const ownerInvitations = "/api/owner/invitations";
const invitationInput = { name: "Restart smoke", durationsMinutes: [30], formats: ["offline"] };

function containerURL() {
  const address = execFileSync("docker", ["port", container, "8080/tcp"], {
    encoding: "utf8",
    timeout: 5000,
  }).trim();
  return new URL(`http://${address}`);
}

let base = containerURL();

async function requestJSON(path, expectedStatus, body) {
  const request = { signal: AbortSignal.timeout(3000), redirect: "error" };
  if (body !== undefined) {
    request.method = "POST";
    request.headers = { "content-type": "application/json" };
    request.body = JSON.stringify(body);
  }
  const response = await fetch(new URL(path, base), request);
  const label = `${request.method ?? "GET"} ${path}`;
  assert.equal(response.status, expectedStatus, label);
  assert.match(response.headers.get("content-type") ?? "", /^application\/json\b/, label);
  return response.json();
}

await waitForHealth(base);

function publicInvitationPath({ publicPath }) {
  assert.match(publicPath, /^\/i\/[A-Za-z0-9_-]+$/);
  return `/api/public/invitations/${publicPath.slice("/i/".length)}`;
}

const invitation = await requestJSON(ownerInvitations, 201, invitationInput);
const publicInvitation = publicInvitationPath(invitation);
const metadata = await requestJSON(publicInvitation, 200);
assert.equal(metadata.ownerTimeZone, "UTC");

// Use the last working date in the default window, well away from now.
const bookingDate = new Date(`${metadata.bookingWindow.endDate}T00:00:00Z`);
while (bookingDate.getUTCDay() === 0 || bookingDate.getUTCDay() === 6) {
  bookingDate.setUTCDate(bookingDate.getUTCDate() - 1);
}
const date = bookingDate.toISOString().slice(0, 10);
const availability = await requestJSON(
  `${publicInvitation}/availability?date=${date}&durationMinutes=30`,
  200,
);
const [start] = availability.starts;
assert.ok(start, `Expected a free start on ${date}`);
const meeting = await requestJSON(`${publicInvitation}/meetings`, 201, {
  expectedRevision: availability.revision,
  start,
  durationMinutes: 30,
  title: "Restart smoke Meeting",
  wisherName: "Smoke Wisher",
  format: "offline",
  location: "Office",
});
assert.ok(meeting.id, "Expected a confirmed Meeting");

const updatedTimeZone = "Europe/Samara";
await writeFile(configPath, JSON.stringify({ ownerTimeZone: updatedTimeZone }));
const invitations = await requestJSON(ownerInvitations, 200);
assert.deepEqual(
  invitations.invitations.map(({ id }) => id),
  [invitation.id],
);
const unchangedMetadata = await requestJSON(publicInvitation, 200);
assert.equal(unchangedMetadata.ownerTimeZone, "UTC", "Running process must not hot-reload config");

execFileSync("docker", ["restart", container], { timeout: 30_000 });
// Docker can assign a different host port when restarting the same container.
base = containerURL();
await waitForHealth(base);

assert.deepEqual((await requestJSON(ownerInvitations, 200)).invitations, []);
const missing = await requestJSON(publicInvitation, 404);
assert.equal(missing.error.code, "invitation_not_found");

const replacement = await requestJSON(ownerInvitations, 201, invitationInput);
const reloadedMetadata = await requestJSON(publicInvitationPath(replacement), 200);
assert.equal(
  reloadedMetadata.ownerTimeZone,
  updatedTimeZone,
  "Restart must reread the mounted config",
);

console.log(
  "Docker restart smoke passed: config reloaded, Owner Invitations empty, old token missing.",
);
