/** The status page and the list of the jobs. */

import { get, repeat } from "./api.js";
import { el, icon, loading, refresh, show } from "./dom.js";
import { ago, dateTime, duration, t } from "./texts.js";

const WAIT = 3000;

/** A filter makes the server read the record of each job. */
const WAIT_FILTERED = 10000;

/** The jobs that the status page shows. */
const RECENT = 8;

/** The registrations that the status page shows, and more only when they need a look. */
const SHOWN = 10;

/** The milliseconds that the icon of a running job takes for one turn. */
const TURN = 1200;

const STATE_ICONS = {
  success: "check",
  failure: "cross",
  abandoned: "cross",
  cancelled: "dash",
  skipped: "dash",
  running: "ring",
  pending: "ring",
  cut: "mark",
  unreadable: "mark",
};

/** How a job ended, or what it does. */
export function stateOf(job) {
  if (job.record?.conclusion) {
    return job.record.conclusion;
  }
  if (job.running) {
    return "running";
  }
  return job.record ? "cut" : "unreadable";
}

/** The icon of a state; its name is there for screen readers and on hover. */
export function stateIcon(state) {
  const name = t(`state.${state}`);
  const shape = icon(STATE_ICONS[state]);
  if (state === "running") {
    // A new icon turns on from where the one before it was.
    shape.style.animationDelay = `-${Date.now() % TURN}ms`;
  }
  return el(
    "span",
    { class: `state state-${state}`, role: "img", "aria-label": name, title: name },
    shape,
  );
}

/** The time a record took until its end, or until now while it runs. */
export function took(record, running) {
  const end = record.finished_at ?? (running ? new Date() : null);
  return record.started_at && end ? duration(record.started_at, end) : null;
}

function jobRow(job) {
  const record = job.record;
  const run = record && [record.workflow, record.run_number && `#${record.run_number}`];
  const about = record
    ? [record.repository, run.filter(Boolean).join(" "), record.event, record.registration]
    : [t("job.unreadable")];
  return el(
    "li",
    { class: "job-row" },
    stateIcon(stateOf(job)),
    el(
      "div",
      { class: "job-main" },
      el("a", { href: `#/jobs/${job.id}` }, record?.name || job.id),
      el("p", { class: "job-about muted" }, ...about.filter(Boolean).map((one) => el("span", {}, one))),
    ),
    record &&
      el(
        "div",
        { class: "job-time muted" },
        el(
          "time",
          { datetime: record.started_at, title: dateTime(record.started_at) },
          ago(record.started_at),
        ),
        el("span", {}, took(record, job.running)),
      ),
    icon("chevron"),
  );
}

function jobList(jobs) {
  return jobs.length === 0
    ? el("p", { class: "empty" }, t("jobs.none"))
    : el("ul", { class: "rows" }, ...jobs.map(jobRow));
}

/**
 * What the address `url` of a registration is called and where it leads, or
 * null without an address. A text that is no address of a web page leads
 * nowhere.
 */
export function placeOf(url) {
  if (!url) {
    return null;
  }
  const address = URL.canParse(url) ? new URL(url) : null;
  if (!["https:", "http:"].includes(address?.protocol)) {
    return { text: url, href: null };
  }
  const path = address.pathname.replace(/^\/|\/$/g, "");
  const host = address.host === "github.com" ? null : address.host;
  return { text: [host, path].filter(Boolean).join("/") || address.host, href: address.href };
}

function placeLink(url) {
  const place = placeOf(url);
  return place && el(place.href ? "a" : "span", { href: place.href, rel: "noreferrer" }, place.text);
}

/** A registration and what it does, with `actions` at the end. */
export function registrationRow(registration, ...actions) {
  const job = registration.job
    ? el("a", { href: `#/jobs/${registration.job}` }, t("status.job"))
    : t(registration.busy ? "status.job" : "status.idle");
  return el(
    "li",
    { class: "registration-row" },
    el("span", { class: `dot dot-${registration.link}`, "aria-hidden": "true" }),
    el(
      "div",
      { class: "job-main" },
      el(
        "div",
        { class: "registration-name" },
        el("strong", {}, registration.name),
        placeLink(registration.url),
      ),
      el("p", { class: "muted" }, t(`link.${registration.link}`)),
      registration.failure && el("p", { class: "field-failure" }, registration.failure),
    ),
    registration.link === "connected" && el("span", { class: "muted" }, job),
    ...actions,
  );
}

export function facts(pairs) {
  const known = pairs.filter(([, value]) => value);
  return el(
    "dl",
    { class: "facts" },
    ...known.map(([key, value]) => el("div", {}, el("dt", {}, t(key)), el("dd", {}, value))),
  );
}

/** Whether a registration has lost GitHub or never reached it. */
function hasProblem({ link }) {
  return ["failed", "disconnected", "reconnecting"].includes(link);
}

/**
 * The registrations with a problem first, the failed ones before the others,
 * then the ones that run a job and then the rest, each in the order given.
 * `urgent` is the number of those before the rest.
 */
export function ordered(registrations) {
  const rank = (one) => {
    if (one.failure || one.link === "failed") {
      return 0;
    }
    if (hasProblem(one)) {
      return 1;
    }
    return one.busy ? 2 : 3;
  };
  const sorted = registrations.toSorted((a, b) => rank(a) - rank(b));
  return { sorted, urgent: sorted.filter((one) => rank(one) < 3).length };
}

/** What the reader is told about all `registrations`: the text and its values. */
export function aboutAll(registrations) {
  const total = registrations.length;
  const count = registrations.filter(hasProblem).length;
  if (count > 0) {
    return { about: "status.problems", values: { count, total } };
  }
  const isFine = total > 0 && registrations.every(({ link }) => link === "connected");
  return isFine ? { about: "status.connected", values: {} } : null;
}

function registrationList(registrations) {
  if (registrations.length === 0) {
    const add = el("a", { class: "button primary", href: "#/registrations" }, t("registrations.add"));
    return el("div", { class: "empty" }, el("p", {}, t("status.none")), add);
  }
  const { sorted, urgent } = ordered(registrations);
  const shown = sorted.slice(0, Math.max(urgent, SHOWN));
  const told = aboutAll(registrations);
  return [
    told && el("p", { class: "muted" }, t(told.about, told.values)),
    el("ul", { class: "rows" }, ...shown.map((one) => registrationRow(one))),
    shown.length < sorted.length &&
      el("p", {}, el("a", { href: "#/registrations" }, t("status.all_registrations"))),
  ];
}

export function statusView(root, signal) {
  repeat(signal, WAIT, async () => {
    const [status, page] = await Promise.all([
      get("/api/status", signal),
      get("/api/jobs?page=1", signal),
    ]);
    refresh(
      root,
      el("h1", {}, t("menu.status")),
      status.restarting && el("p", { class: "notice" }, t("restart.waiting")),
      status.hold && el("p", { class: "notice" }, t(`hold.${status.hold.reason}`, status.hold)),
      el("h2", {}, t("status.registrations")),
      registrationList(status.registrations),
      el("h2", {}, t("status.recent")),
      jobList(page.jobs.slice(0, RECENT)),
      page.total > RECENT && el("p", {}, el("a", { href: "#/jobs" }, t("status.all"))),
    );
  });
}

/** The states that the list can be filtered by. */
const STATES = ["failure", "success", "cancelled", "skipped", "running", "cut", "abandoned"];

/** The parts of a filter, in the order of the page. */
const PARTS = ["state", "repository", "registration"];

/** The page and the filter that the query `query` of the address asks for. */
export function askedFor(query) {
  const values = new URLSearchParams(query);
  const page = Number(values.get("page"));
  const state = values.get("state");
  return {
    page: Number.isInteger(page) && page > 0 ? page : 1,
    state: STATES.includes(state) ? state : "",
    repository: values.get("repository") ?? "",
    registration: values.get("registration") ?? "",
  };
}

/** The query for what `askedFor` gave; it leaves out what is not filtered. */
export function queryOf({ page, ...filter }) {
  const parts = PARTS.filter((part) => filter[part]).map((part) => [part, filter[part]]);
  return new URLSearchParams([...parts, ...(page > 1 ? [["page", page]] : [])]).toString();
}

function listAddress(asked) {
  const query = queryOf(asked);
  return query ? `#/jobs?${query}` : "#/jobs";
}

/** The lists that filter the jobs. A choice leads to the address of its list. */
class Filter {
  #asked;
  #selects;

  constructor(asked) {
    this.#asked = asked;
    this.#selects = new Map(PARTS.map((part) => [part, this.#select(part)]));
    this.#fill("state", STATES, (state) => t(`state.${state}`));
    this.#fill("repository", []);
    this.#fill("registration", []);
    this.element = el("div", { class: "filter" }, ...this.#selects.values());
  }

  /** Offers the names that the jobs of the history have. */
  offer({ repositories, registrations }) {
    this.#fill("repository", repositories);
    this.#fill("registration", registrations);
  }

  #select(part) {
    const change = () => {
      const next = { ...this.#asked, page: 1, [part]: select.value };
      location.hash = listAddress(next);
    };
    const select = el("select", { id: `filter-${part}`, "aria-label": t(`jobs.${part}`), on: { change } });
    return select;
  }

  /** A list with one name only is no choice, unless it is in use. */
  #fill(part, names, textOf = (name) => name) {
    const chosen = this.#asked[part];
    const all = chosen && !names.includes(chosen) ? [chosen, ...names] : names;
    const options = [["", t(`jobs.${part}.all`)], ...all.map((name) => [name, textOf(name)])];
    const select = this.#selects.get(part);
    select.replaceChildren(
      ...options.map(([value, text]) => el("option", { value, selected: value === chosen }, text)),
    );
    select.hidden = !chosen && names.length < 2;
  }
}

function pager(page, asked) {
  const pages = Math.ceil(page.total / page.page_size);
  if (pages <= 1 && page.page === 1) {
    return null;
  }
  const link = (number, key, there) =>
    there
      ? el("a", { class: "button", href: listAddress({ ...asked, page: number }) }, t(key))
      : null;
  return el(
    "nav",
    { class: "pager", "aria-label": t("jobs.pages") },
    link(page.page - 1, "jobs.newer", page.page > 1),
    el("span", { class: "muted" }, t("jobs.page", { page: page.page, pages })),
    link(page.page + 1, "jobs.older", page.page < pages),
  );
}

function noMatch() {
  const all = el("a", { class: "button", href: "#/jobs" }, t("jobs.show_all"));
  return el("div", { class: "empty" }, el("p", {}, t("jobs.no_match")), all);
}

/** The jobs that the query `query` of the address asks for. */
export function jobsView(root, signal, query) {
  const asked = askedFor(query);
  const isFiltered = PARTS.some((part) => asked[part]);
  const filter = new Filter(asked);
  const list = el("div", {}, loading(t("loading")));
  show(root, el("h1", {}, t("menu.jobs")), filter.element, list);
  repeat(signal, WAIT, async () => {
    filter.offer(await get("/api/job-choices", signal));
    return false;
  });
  repeat(signal, isFiltered ? WAIT_FILTERED : WAIT, async () => {
    const page = await get(`/api/jobs?${queryOf(asked)}`, signal);
    const jobs = isFiltered && page.total === 0 ? noMatch() : jobList(page.jobs);
    refresh(list, jobs, pager(page, asked));
  });
}
