"""ET002: git commit is computed but only printed, never attached to the run."""

import subprocess

import mlflow


def train():
    commit = subprocess.check_output(["git", "rev-parse", "HEAD"]).decode().strip()
    print(f"Running commit {commit}")
    with mlflow.start_run():
        mlflow.log_param("learning_rate", 0.01)
        mlflow.log_metric("accuracy", 0.94)


if __name__ == "__main__":
    train()
