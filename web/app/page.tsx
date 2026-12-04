import Link from "next/link";
import Image from "next/image";

export default function Home() {
  return (
    <main id="content" className="home">
      <div className="home-masthead" aria-labelledby="home-title">
        <h1 id="home-title" className="visually-hidden">Genome AI Labs</h1><div className="home-masthead-image"><Image src="/main.png" alt="Genome AI Labs" width={6250} height={6250} priority /></div>
      </div>

      <p className="home-announcement"><span className="home-badge">LIVE</span><Link href="/news">Explore the research news</Link></p>

      <div className="home-prose">
        <section id="mission" aria-label="Our mission">
          <p>Genome AI Labs is building an autonomous scientific research operating system. We are building a computational laboratory that follows published work, tests specific claims, and preserves the evidence behind every conclusion.</p>
          <p>Scientific progress depends on knowing what was measured, under which conditions, and what remains uncertain. Genome AI Labs brings papers, technical articles, source history, experiment plans, and results into a traceable workflow. The goal is to help researchers reproduce, challenge, and extend computational research with clear provenance and careful use of compute.</p>
          <p>Our initial focus is AI inference, algorithms, agents, retrieval, and computer systems. The <Link href="/news">news page</Link> shows collected publications; <Link href="/research">research progress</Link> and <Link href="/sources">sources</Link> show recorded work and feed health. A catalog entry is a starting point for investigation, not a verified result.</p>
        </section>

        <section id="approach" aria-labelledby="approach-heading">
          <h2 id="approach-heading">Science is stronger when evidence is traceable</h2>
          <p><em>Every claim needs a source.</em> We preserve publication versions and provenance so that a researcher can follow a statement back to its source. Proposed claims and hypotheses stay distinct from independently measured findings.</p>
        </section>

        <section id="method" aria-labelledby="method-heading">
          <h2 id="method-heading">Research should run on explicit contracts</h2>
          <p><em>Experiments begin with the conditions.</em> A meaningful comparison specifies the baseline, dataset, hardware, seeds, stopping rule, metrics, and budget before execution. The research kernel is designed to record failed and inconclusive runs alongside successes.</p>
          <p><em>Verification is a separate step.</em> Numerical results should resolve to immutable run evidence and a versioned protocol. Reusing a cached computation can save resources, but cannot count as an independent replication.</p>
        </section>

        <section id="foundations" aria-labelledby="foundations-heading">
          <h2 id="foundations-heading">Solid foundations matter</h2>
          <p><em>Systems engineering serves the scientific method.</em> Research execution, context selection, model routing, and scheduling must work together within resource limits. We measure progress in supported findings and reproducible work per dollar, token, and compute hour.</p>
          <p>Genome AI Labs is under active development. The current news page exposes real feed metadata and review status; claim verification and isolated experiment execution are still being built. We state implementation limits plainly so collected literature is never mistaken for completed research.</p>
        </section>

        <section id="join" aria-labelledby="join-heading">
          <h2 id="join-heading">Explore the lab</h2>
          <p>See newly collected papers and technical articles, inspect source health, and follow the work awaiting review.</p>
          <Link className="home-pill" href="/news">Read the news</Link>
        </section>
      </div>
    </main>
  );
}
