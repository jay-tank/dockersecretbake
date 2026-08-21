from django.db import migrations, models


class Migration(migrations.Migration):

    dependencies = [
        ("myapp", "0001_initial"),
    ]

    operations = [
        migrations.AddField(
            model_name="widget",
            name="name",
            field=models.CharField(max_length=100, default=""),
        ),
    ]
