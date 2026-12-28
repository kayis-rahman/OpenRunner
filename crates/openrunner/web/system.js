/** The system page: what the service runs on and its restart. */

import { get, post, repeat } from "./api.js";
import { ask } from "./ask.js";
import { el, refresh, show } from "./dom.js";
import { facts } from "./jobs.js";
import { dateTime, errorText, t } from "./texts.js";

const WAIT = 3000;

/** What the service is and what it runs on. */
function serviceFacts(status) {
  return facts([
    ["status.machine", status.machine],
    ["status.version", status.version],
    ["status.system", `${status.os} ${status.architecture}`],
    ["status.started", dateTime(status.started_at)],
  ]);
}

/** What the reader is told about a restart in this state of the service. */
function aboutRestart(status) {
  if (status.restarting) {
    return "restart.waiting";
  }
  return status.can_restart ? "restart.about" : "restart.impossible";
}

/** Something that the service does after a question to the reader. */
class Action {
  #signal;
  #word;
  #run;
  /** The names of the registrations that run a job. */
  #busy = [];
  #about = el("p", {});
  #button;
  #failure = el("p", { class: "failure", role: "alert", hidden: true });

  /**
   * The keys of the texts start with `word`, and `kind` is the look of the
   * button. `run` starts the action.
   */
  constructor(signal, word, kind, run) {
    this.#signal = signal;
    this.#word = word;
    this.#run = run;
    const on = { click: () => this.#ask() };
    this.#button = el("button", { type: "button", class: `button ${kind}`, on }, t(word));
    this.element = el(
      "section",
      { class: "action" },
      el("h2", {}, t(`${word}.title`)),
      this.#about,
      this.#button,
      this.#failure,
    );
  }

  /** Shows the text `about`, if any, and the button only when `isOpen`. */
  tell(about, isOpen) {
    this.#about.hidden = !about;
    this.#about.textContent = about ? t(about) : "";
    this.#button.hidden = !isOpen;
    if (!isOpen) {
      this.#failure.hidden = true;
    }
  }

  /** Keeps which of `registrations` run a job, for the question. */
  follow(registrations) {
    this.#busy = registrations.filter(({ busy }) => busy).map(({ name }) => name);
  }

  async #ask() {
    const running = this.#busy.length > 0 && t("restart.busy", { names: this.#busy.join(", ") });
    const question = [t(`${this.#word}.question`), running].filter(Boolean).join(" ");
    if (!(await ask(question, t(this.#word), this.#signal))) {
      return;
    }
    this.#failure.hidden = true;
    this.#button.disabled = true;
    try {
      await this.#run();
    } catch (error) {
      this.#failure.textContent = errorText(error.code, error.key);
      this.#failure.hidden = false;
    }
    this.#button.disabled = false;
  }
}

export function systemView(root, signal) {
  const info = el("div", {});

  const restart = new Action(signal, "restart", "danger", async () => {
    await post("/api/restart", {});
    restart.tell("restart.waiting", false);
  });

  repeat(signal, WAIT, async () => {
    const status = await get("/api/status", signal);
    refresh(info, serviceFacts(status));
    restart.follow(status.registrations);
    restart.tell(aboutRestart(status), !status.restarting && status.can_restart);
    if (!root.contains(info)) {
      show(root, el("h1", {}, t("menu.system")), info, restart.element);
    }
  });
}
