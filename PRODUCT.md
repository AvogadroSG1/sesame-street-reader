# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

Sesame Street Reader helps people who read, write, or review technical Markdown.

The tuning page helps first-time users see the benefit before they learn any metrics. They can try it without picking Target Values.

## Product purpose

Show readers where a Document is hard to follow.

A writing agent can use those findings to revise the text without losing its meaning.

## Positioning

The tool points to evidence in the text. It does not grade the writing.

Readers decide what works for them and their audience.

## Operating context

The CLI and MCP Server measure Markdown locally.

A supported MCP Host opens visual tuning in a local browser. Users can start with a sample instead of supplying a Document.

## Capabilities and constraints

- **No preset targets.** Target Values are optional goals, not pass/fail rules.
- **Keep the original.** A tuning rewrite is a separate version of the Document.
- **Save by consent.** Tuning writes only approved changes to User Preferences. It never changes Project Config.
- **Report missing scores.** Pure-Go metrics work without the Sidecar. Model-dependent scores show as unavailable when the tool cannot measure them.

## Evidence on hand

- [Before and after](README.md#before-and-after) shows a real project example. It is not a customer case study.
- The [Wayfinder map](docs/wayfinder/target-value-tuning/map.md) indexes the tuning decisions and research.
