#!/usr/bin/env python3
"""Draws the README animation, conversation.*.svg.

Edit the texts or the times below, then run: python3 docs/assets/animation.py
"""
import pathlib
from html import escape

INK, GREY, LINE, PAPER = "#1f2933", "#52606d", "#c3ccd5", "#f5f7fa"
BLUE, PALE, AMBER, CREAM, RED, GREEN = "#2b6cb0", "#e8f1fb", "#9a5b00", "#fff6e5", "#b42318", "#1a7f4b"

L = {
    "fr": dict(
        A="Alice et son agent", B="Bob et son agent", alice="Alice", bob="Bob", agent="Agent", hook="Hook",
        a1=["Comment les équipes vont-elles", "se connecter à l'espace partagé ?"],
        a2=["Un mot de passe par équipe,", "ou le compte GitHub de chacun ?"],
        a3=["C'est tranché : on se connecte", "avec son compte GitHub,", "pas de mot de passe."],
        b1=["Écris le message d'accueil :", "comment se connecter ?"],
        b2=["« Bienvenue ! Étape 1 :", "choisissez un mot de passe. »"],
        b3=["Parfait, finalise le message", "d'accueil."],
        b0=["Alice travaille aussi", "sur l'authentification."],
        b4=["Décision d'Alice : connexion", "avec le compte GitHub,", "sans mot de passe."],
        b5=["Je corrige. « Étape 1 : connectez-", "vous avec votre compte GitHub. »"],
        form="Formulaire de l'agent", subject="sujet", decision="décision", same="même liste",
        text=["Connexion avec le compte GitHub,", "sans mot de passe."],
        clf="Classifieur", clf2="petit modèle ou calcul : il choisit dans", clf3="la liste, et répond par oui ou non",
        enum="sujets", closed="liste fermée (enum)", impact="impact", impact2="nouveau et ferme ?", yes="oui", no="non",
        subjects=["authentification", "stockage", "classifieur", "documentation"],
        space="Espace de tuples", space2="écrit par le code, jamais par le modèle",
        sub="abonnement", dec="décision",
        steps=["Alice parle d'un sujet avec son agent.",
               "Un hook donne le message au classifieur, qui choisit dans une liste fermée.",
               "Le code inscrit le sujet dans l'espace : Alice parle d'authentification.",
               "Bob, dans sa propre session, parle du même sujet.",
               "Alice décide. Le classifieur le repère et le rappelle à son agent.",
               "L'agent d'Alice remplit un formulaire. Le sujet vient de la même liste.",
               "Le code vérifie le formulaire et publie la décision.",
               "Bob envoie un message : un hook transmet la décision à son agent.",
               "L'agent de Bob corrige à temps. Personne n'a eu à le prévenir."],
        title="Avec au-courant : la décision d'Alice arrive à l'agent de Bob",
        desc="Alice parle d'authentification ; le classifieur choisit ce sujet dans une liste fermée et le code l'inscrit dans l'espace de tuples. Bob parle du même sujet. Alice décide : compte GitHub, pas de mot de passe. Le classifieur répond impact oui, l'agent d'Alice remplit un formulaire dont le sujet vient de la même liste, et le code publie la décision. Au message suivant de Bob, un hook la transmet à son agent, qui corrige le message d'accueil."),
    "en": dict(
        A="Alice and an agent", B="Bob and an agent", alice="Alice", bob="Bob", agent="Agent", hook="Hook",
        a1=["How will teams sign in", "to the shared space?"],
        a2=["One password per team, or", "everyone's GitHub account?"],
        a3=["It's settled: people sign in", "with their GitHub account,", "no password."],
        b1=["Write the welcome message:", "how do people sign in?"],
        b2=["“Welcome! Step 1:", "choose a password.”"],
        b3=["Perfect, finalise the welcome", "message."],
        b0=["Alice is also working", "on authentication."],
        b4=["Alice's decision: sign in", "with a GitHub account,", "no password."],
        b5=["Correcting it. “Step 1: sign in", "with your GitHub account.”"],
        form="The agent's form", subject="subject", decision="decision", same="same list",
        text=["Sign in with a GitHub account,", "no password."],
        clf="Classifier", clf2="small model or computation: it picks", clf3="from the list, and answers yes or no",
        enum="subjects", closed="closed list (enum)", impact="impact", impact2="new and firm?", yes="yes", no="no",
        subjects=["authentication", "storage", "classifier", "documentation"],
        space="Tuple space", space2="written by code, never by the model",
        sub="subscription", dec="decision",
        steps=["Alice talks about a subject with an agent.",
               "A hook gives the message to the classifier, which picks from a closed list.",
               "Code records the subject in the space: Alice is on authentication.",
               "Bob, in a separate session, talks about the same subject.",
               "Alice decides. The classifier spots it and reminds Alice's agent.",
               "Alice's agent fills in a form. The subject comes from the same list.",
               "Code checks the form and publishes the decision.",
               "Bob sends a message: a hook passes the decision to Bob's agent.",
               "Bob's agent corrects in time. Nobody had to pass the word on."],
        title="With au-courant: Alice's decision reaches Bob's agent",
        desc="Alice talks about authentication; the classifier picks this subject from a closed list and code records it in the tuple space. Bob talks about the same subject. Alice decides: GitHub account, no password. The classifier answers impact yes, Alice's agent fills in a form whose subject comes from the same list, and code publishes the decision. At Bob's next message, a hook passes it to Bob's agent, which corrects the welcome message."),
}


class Film:
    """An SVG whose elements appear and leave at given seconds. Without
    animation, it shows its last image."""

    def __init__(self, width, height, seconds, title, desc):
        self.w, self.h, self.T, self.title, self.desc = width, height, seconds, title, desc
        self.css, self.body, self.n = [], [], 0

    def add(self, *parts):
        self.body += parts

    def cls(self, frames, final, ease="linear"):
        self.n += 1
        keys = "".join(f"{100 * t / self.T:.3f}%{{{v}}}" for t, v in frames)
        self.css.append(f".k{self.n}{{{final};animation:k{self.n} {self.T}s {ease} infinite}}@keyframes k{self.n}{{{keys}}}")
        return f"k{self.n}"

    def show(self, start, end, *parts):
        frames = [(0, "opacity:0"), (start, "opacity:0"), (start + .35, "opacity:1")]
        if end:
            frames += [(end - .2, "opacity:1"), (end, "opacity:0"), (self.T, "opacity:0")]
        else:
            frames += [(self.T, "opacity:1")]
        c = self.cls(frames, f"opacity:{0 if end else 1}")
        self.add(f'<g class="{c}">', *parts, "</g>")

    def fly(self, start, a, b, color=BLUE, last=1.1):
        at = lambda p: f"transform:translate({p[0]}px,{p[1]}px)"
        c = self.cls([(0, at(a)), (start + .2, at(a)), (start + last, at(b)), (self.T, at(b))], at(b), "ease-in-out")
        self.show(start, start + last + .35, f'<g class="{c}"><circle r="15" fill="{color}" opacity=".2"/><circle r="8" fill="{color}"/></g>')

    def write(self, path):
        path.write_text(
            f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {self.w} {self.h}" role="img" aria-labelledby="t d">\n'
            f'<title id="t">{escape(self.title)}</title><desc id="d">{escape(self.desc)}</desc>\n'
            "<style>text{font-family:-apple-system,'Segoe UI','Noto Sans',Helvetica,Arial,sans-serif}"
            "text.mono{font-family:ui-monospace,Menlo,Consolas,'Noto Sans Mono',monospace}\n" + "\n".join(self.css) +
            "\n@media (prefers-reduced-motion:reduce){*{animation:none!important}}</style>\n" + "\n".join(self.body) + "\n</svg>\n")


def box(x, y, w, h, fill="#fff", stroke=LINE, sw=1.5, rx=10):
    return f'<rect x="{x}" y="{y}" width="{w}" height="{h}" rx="{rx}" fill="{fill}" stroke="{stroke}" stroke-width="{sw}"/>'


def text(x, y, s, size=15, fill=INK, weight=400, anchor="start", mono=False):
    return f'<text x="{x}" y="{y}" font-size="{size}" fill="{fill}" font-weight="{weight}" text-anchor="{anchor}"{" class=" + chr(34) + "mono" + chr(34) if mono else ""}>{escape(s)}</text>'


def bubble(x, y, who, lines, style="person", w=272):
    fill, stroke, ink = {"person": ("#fff", "#9aa5b1", GREY), "agent": (PALE, "#9dc1e6", BLUE),
                         "hook": (CREAM, AMBER, AMBER), "good": ("#e8f6ee", GREEN, GREEN)}[style]
    return [box(x, y, w, 30 + 19 * len(lines), fill, stroke), text(x + 12, y + 19, who, 13, ink, 700),
            *(text(x + 12, y + 39 + 19 * i, s) for i, s in enumerate(lines))]


def caption(f, steps, times):
    for i, s in enumerate(steps):
        f.show(times[i], times[i + 1] if i + 1 < len(steps) else None,
               f'<circle cx="38" cy="39" r="16" fill="{BLUE}"/>', text(38, 45, str(i + 1), 17, "#fff", 700, "middle"),
               text(66, 46, s, 20, INK, 600))


def panels(f, t, bottom):
    for x, name in ((16, t["A"]), (648, t["B"])):
        f.add(box(x, 72, 296, bottom - 72, PAPER), text(x + 148, 95, name, 16, INK, 700, "middle"))


def draw(t, path):
    f = Film(960, 640, 56, t["title"], t["desc"])
    f.add(box(1, 1, 958, 638, rx=14))
    panels(f, t, 624)
    caption(f, t["steps"], [0, 3.5, 10, 14.5, 25, 33, 38, 42, 48])

    # The classifier: the list never changes, only the choice does.
    f.add(box(328, 72, 304, 290, "#fff", BLUE, 2), text(344, 96, t["clf"], 17, BLUE, 700),
          text(344, 115, t["clf2"], 13, GREY), text(344, 131, t["clf3"], 13, GREY),
          text(344, 160, t["enum"], 14, INK, 700, mono=True), text(616, 160, t["closed"], 13, GREY, anchor="end"))
    row = lambda i: 169 + 33 * i
    for i, s in enumerate(t["subjects"]):
        f.add(box(344, row(i), 272, 28, PAPER, LINE, 1.2, 7), f'<circle cx="360" cy="{row(i) + 14}" r="5.5" fill="#fff" stroke="{GREY}" stroke-width="1.3"/>',
              text(376, row(i) + 19, s, 14, mono=True))
    f.add(text(344, 331, t["impact"], 14, INK, 700, mono=True), text(344, 348, t["impact2"], 13, GREY))
    chip = lambda x, s, on: [box(x, 316, 64, 30, on or PAPER, on or LINE, 1.2, 15), text(x + 32, 336, s, 14, "#fff" if on else GREY, 700 if on else 400, "middle", True)]
    f.add(*chip(480, t["no"], None), *chip(552, t["yes"], None))

    def judge(start, end, impact):
        """The classifier hesitates over the list, then settles."""
        for k, i in enumerate((1, 2, 3)):
            f.show(start + .4 * k, start + .4 * k + .5, box(344, row(i), 272, 28, "none", BLUE, 2.5, 7))
        f.show(start + 1.4, end, box(344, row(0), 272, 28, BLUE, BLUE, 1.2, 7), f'<circle cx="360" cy="{row(0) + 14}" r="5.5" fill="#fff"/>',
               text(376, row(0) + 19, t["subjects"][0], 14, "#fff", 700, mono=True))
        f.show(start + 2.2, end, *(chip(552, t["yes"], GREEN) if impact else chip(480, t["no"], GREY)))

    # The space.
    f.add(box(328, 378, 304, 246, PALE, BLUE, 2), text(344, 402, t["space"], 17, BLUE, 700), text(344, 421, t["space2"], 13, GREY))
    name = t["subjects"][0]
    f.show(11.3, None, box(338, 432, 284, 46), text(348, 451, f'("{t["sub"]}", Alice,', 13, mono=True), text(348, 469, f' "{name}")', 13, mono=True))
    f.show(20.6, None, box(338, 484, 284, 46), text(348, 503, f'("{t["sub"]}", Bob,', 13, mono=True), text(348, 521, f' "{name}")', 13, mono=True))
    f.show(39.6, None, box(338, 536, 284, 80, CREAM, AMBER, 2), text(348, 555, f'("{t["dec"]}", Alice,', 13, AMBER, 700, mono=True),
           text(348, 573, f' "{name}",', 13, mono=True), text(356, 591, t["text"][0], 13), text(356, 608, t["text"][1], 13))

    # Alice speaks.
    f.show(.5, None, *bubble(28, 108, t["alice"], t["a1"]))
    f.fly(3.8, (290, 142), (345, 142))
    judge(5.2, 14.5, False)
    f.fly(10.2, (480, 197), (480, 450))
    f.show(12.2, None, *bubble(28, 184, t["agent"], t["a2"], "agent"))
    # So does Bob.
    f.show(15, None, *bubble(660, 108, t["bob"], t["b1"]))
    f.fly(16.2, (670, 142), (615, 142))
    judge(17.2, 25, False)
    f.fly(19.5, (480, 197), (480, 505))
    f.fly(20.9, (615, 455), (670, 215), AMBER)
    f.show(22, None, *bubble(660, 184, t["hook"], t["b0"], "hook"))
    f.show(23, None, *bubble(660, 260, t["agent"], t["b2"], "agent"))
    # Alice decides.
    f.show(25.5, None, *bubble(28, 260, t["alice"], t["a3"]))
    f.fly(28, (290, 300), (345, 300))
    judge(29.2, 42, True)
    f.fly(33.2, (560, 331), (290, 400), AMBER)
    f.show(34.4, None, box(28, 355, 272, 164, CREAM, AMBER, 2), text(40, 376, t["form"], 13, AMBER, 700),
           text(40, 400, t["subject"], 14, INK, 700, mono=True), text(288, 400, t["same"], 13, GREY, anchor="end"),
           box(40, 408, 248, 28, BLUE, BLUE, 1.2, 7), text(52, 427, name, 14, "#fff", 700, mono=True), text(274, 427, "▾", 14, "#fff", 700, "middle"),
           text(40, 460, t["decision"], 14, INK, 700, mono=True), text(40, 482, t["text"][0], 15), text(40, 501, t["text"][1], 15))
    f.fly(38.3, (290, 440), (345, 575), AMBER)
    # Bob is told.
    f.show(42.4, None, *bubble(660, 336, t["bob"], t["b3"]))
    f.fly(43.8, (615, 575), (670, 460), AMBER)
    f.show(45, None, *bubble(660, 412, t["hook"], t["b4"], "hook"))
    f.show(48.6, None, *bubble(660, 507, t["agent"], t["b5"], "good"))
    f.write(path)


here = pathlib.Path(__file__).parent
for lang, t in L.items():
    draw(t, here / f"conversation.{lang}.svg")
