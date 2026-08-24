"""Clean: mlflow.autolog() is present, so MLflow's built-in git-commit tagging
(mlflow.source.git.commit) applies to every run in this file."""

import mlflow

mlflow.autolog()


def train():
    with mlflow.start_run():
        mlflow.log_param("learning_rate", 0.01)
        mlflow.log_metric("accuracy", 0.94)


if __name__ == "__main__":
    train()
