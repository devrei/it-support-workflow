# Derived data

Reproducible, sanitized outputs derived from the Kaggle source belong here.

The transformation should:

- normalize topic casing, including `Pricing and Licensing` versus `Pricing and licensing`;
- replace agent names with stable synthetic identifiers;
- remove latitude and longitude unless the application has a concrete use for them;
- preserve source ticket IDs only when needed for lineage;
- document every renamed, removed, or generated field;
- produce deterministic output from the unchanged source artifact.

Generated files are ignored until we decide which minimal fixtures belong in the public repository.

