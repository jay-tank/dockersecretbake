import textwrap

from experimenttag.scanner import scan_source


def _scan(src):
    return scan_source(textwrap.dedent(src), file_path="test.py")


def test_mlflow_no_capture_is_et001():
    findings = _scan(
        """
        import mlflow

        with mlflow.start_run():
            mlflow.log_param("lr", 0.01)
            mlflow.log_metric("acc", 0.9)
        """
    )
    assert len(findings) == 1
    assert findings[0].code == "ET001"
    assert findings[0].platform == "mlflow"


def test_mlflow_autolog_present_is_clean():
    findings = _scan(
        """
        import mlflow

        mlflow.autolog()

        with mlflow.start_run():
            mlflow.log_param("lr", 0.01)
        """
    )
    assert findings == []


def test_mlflow_manual_git_attached_is_clean():
    findings = _scan(
        """
        import subprocess
        import mlflow

        def train():
            commit = subprocess.check_output(["git", "rev-parse", "HEAD"]).decode()
            with mlflow.start_run():
                mlflow.log_param("git_commit", commit)
                mlflow.log_metric("acc", 0.9)
        """
    )
    assert findings == []


def test_mlflow_git_computed_but_not_logged_is_et002():
    findings = _scan(
        """
        import subprocess
        import mlflow

        def train():
            commit = subprocess.check_output(["git", "rev-parse", "HEAD"]).decode()
            print(commit)
            with mlflow.start_run():
                mlflow.log_metric("acc", 0.9)
        """
    )
    assert len(findings) == 1
    assert findings[0].code == "ET002"


def test_mlflow_set_tag_with_git_key_is_clean():
    findings = _scan(
        """
        import mlflow

        with mlflow.start_run():
            mlflow.set_tag("mlflow.source.git.commit", "abc123")
            mlflow.log_metric("acc", 0.9)
        """
    )
    assert findings == []


def test_wandb_no_capture_is_et001():
    findings = _scan(
        """
        import wandb

        def train():
            wandb.init(project="demo")
            wandb.log({"acc": 0.9})
        """
    )
    assert len(findings) == 1
    assert findings[0].code == "ET001"
    assert findings[0].platform == "wandb"


def test_wandb_git_key_in_log_dict_is_clean():
    findings = _scan(
        """
        import wandb

        def train():
            wandb.init(project="demo")
            wandb.log({"git_commit": "abc123", "acc": 0.9})
        """
    )
    assert findings == []


def test_wandb_config_update_with_git_var_is_clean():
    findings = _scan(
        """
        import subprocess
        import wandb

        def train():
            commit = subprocess.check_output(["git", "rev-parse", "HEAD"]).decode()
            wandb.init(project="demo")
            wandb.config.update({"commit": commit})
            wandb.log({"acc": 0.9})
        """
    )
    assert findings == []


def test_mlflow_autolog_does_not_shield_wandb_in_same_file():
    findings = _scan(
        """
        import mlflow
        import wandb

        mlflow.autolog()

        def train():
            wandb.init(project="demo")
            wandb.log({"acc": 0.9})
        """
    )
    assert len(findings) == 1
    assert findings[0].code == "ET001"
    assert findings[0].platform == "wandb"


def test_separate_with_blocks_scoped_independently():
    findings = _scan(
        """
        import mlflow

        with mlflow.start_run():
            mlflow.log_param("git_commit", "abc123")
            mlflow.log_metric("acc", 0.9)

        with mlflow.start_run():
            mlflow.log_metric("acc2", 0.8)
        """
    )
    assert len(findings) == 1
    assert findings[0].code == "ET001"


def test_no_tracking_calls_no_findings():
    findings = _scan(
        """
        def add(a, b):
            return a + b
        """
    )
    assert findings == []


def test_git_shell_call_as_non_git_command_ignored():
    findings = _scan(
        """
        import subprocess
        import mlflow

        def train():
            out = subprocess.check_output(["ls", "-la"]).decode()
            with mlflow.start_run():
                mlflow.log_param("dir_listing", out)
        """
    )
    assert len(findings) == 1
    assert findings[0].code == "ET001"
