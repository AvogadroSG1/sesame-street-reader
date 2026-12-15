# File access boundary for path arguments

- Type: grilling
- Status: open
- Blocked by: none
- Beads: none

## Question

The measure tools read a `path`, and `update_target_values` writes into a directory. Which paths may the server read and write? Decide whether it honours client roots, how it treats symlinks and non-Markdown files, and the input size cap.
