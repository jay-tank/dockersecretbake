from django.db import migrations, models


class Migration(migrations.Migration):

    dependencies = [
        ("myapp", "0001_initial"),
    ]

    operations = [
        migrations.AddField(
            model_name="widget",
            name="price",
            field=models.DecimalField(max_digits=10, decimal_places=2, default=0),
        ),
    ]
