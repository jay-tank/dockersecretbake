from django.db import migrations, models


class Migration(migrations.Migration):

    dependencies = [
        ("otherapp", "0003_squashed_state"),
    ]

    operations = [
        migrations.CreateModel(
            name="Widget",
            fields=[
                ("id", models.AutoField(primary_key=True)),
            ],
        ),
    ]
