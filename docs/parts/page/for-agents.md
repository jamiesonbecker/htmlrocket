This page is for agents and automated helpers that were pointed at htmlRocket by a human.

<div class="journey-banner">
  <strong>Shortest useful path:</strong>
  <a href="{{base_url}}llm-reference/">LLM Reference</a>
  for compact behavior rules, then
  <a href="{{base_url}}example-site/">Example Site</a>
  for practical structure.
</div>

## What htmlRocket Is

htmlRocket is a static-site generator with a fixed project layout:

- `src/` for routes and assets
- `parts/` for reusable pieces
- `final/` for generated output
- `htmlrocket/` for config

It favors:

- plain files
- fast whole-site rebuilds
- simple composition
- boring deployment

## Best Pages For Agents

<div class="pro-grid">
  <div class="pro-card">
    <strong>Compact reference</strong>
    <a href="{{base_url}}llm-reference/">LLM Reference</a> for commands, layout, placeholder order, and config fields.
  </div>
  <div class="pro-card">
    <strong>Project shape</strong>
    <a href="{{base_url}}example-site/">Example Site</a> for how source routes and parts fit together.
  </div>
  <div class="pro-card">
    <strong>Production usage</strong>
    <a href="{{base_url}}deployment/">Deployment</a> for the static artifact model.
  </div>
  <div class="pro-card">
    <strong>Why it exists</strong>
    <a href="{{base_url}}why-pros/">Why Pros Use htmlRocket</a> for product framing and tradeoffs.
  </div>
</div>

## Important Behavioral Notes

- parts are expanded until the page stops changing
- clean URLs are on by default
- markdown is converted before placeholder expansion
- front matter is lightweight and intentionally small
- whole-site rebuilds are intentional

## If A Human Wants The Friendly Path

Send them to:

- [Your First Website]({{base_url}}your-first-website/)
- [Starter Site]({{base_url}}starter-site/)
- [HTML Basics]({{base_url}}html-basics/)
