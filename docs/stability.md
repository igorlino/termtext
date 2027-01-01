# What stays the same

This is version 0, so a release can break the API, and the [changelog](../CHANGELOG.md) says when one does.
These points hold across the versions:

- The set of replaced characters can only grow, and the replacement stays U+FFFD.
- `Line` and `Text` return clean text as it is, byte for byte.
- `Plain` of what `Command` returns is `Line` of what it was given.
  Which words get which look can change, so compare through `Plain`.
- A shell reads what `Quote` returns as the same argument.
  The form of the quotes can change; a plain word stays without quotes.
- `ColorEnabled` can come to honor more variables that turn color off.
