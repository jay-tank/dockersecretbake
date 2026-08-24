"""ET001: W&B run with git auto-capture disabled and no manual capture."""

import wandb


def train():
    run = wandb.init(project="demo", settings=wandb.Settings(disable_git=True))
    run.log({"accuracy": 0.94})


if __name__ == "__main__":
    train()
