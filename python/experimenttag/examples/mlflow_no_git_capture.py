"""ET001: manual MLflow logging with no git-commit capture anywhere."""

import mlflow


def train():
    with mlflow.start_run():
        mlflow.log_param("learning_rate", 0.01)
        mlflow.log_metric("accuracy", 0.94)


if __name__ == "__main__":
    train()
