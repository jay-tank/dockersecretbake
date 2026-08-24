"""Clean: git commit is captured manually and explicitly attached to the run."""

import subprocess

import mlflow


def train():
    commit = subprocess.check_output(["git", "rev-parse", "HEAD"]).decode().strip()
    with mlflow.start_run():
        mlflow.log_param("git_commit", commit)
        mlflow.log_param("learning_rate", 0.01)
        mlflow.log_metric("accuracy", 0.94)


if __name__ == "__main__":
    train()
