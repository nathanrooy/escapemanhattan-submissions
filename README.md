# escapemanhattan-submissions

Data store for [escapemanhattan.fun](https://escapemanhattan.fun).

## Layout

- `submissions/bike/<hash>.json` — verified bike submissions
- `submissions/foot/<hash>.json` — verified foot submissions

## Workflow

1. GPX uploads on [escapemanhattan.fun](https://escapemanhattan.fun) open a pull request adding a single JSON file under `submissions/<category>/`.
2. Pull requests are manually reviewed and merged into `main`.
3. Merging into `main` triggers a workflow that rebuilds the compiled leaderboard data.
