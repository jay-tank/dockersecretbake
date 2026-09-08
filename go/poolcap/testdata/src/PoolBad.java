import com.zaxxer.hikari.HikariConfig;
import com.zaxxer.hikari.HikariDataSource;

public class PoolBad {
    public static HikariDataSource connect() {
        HikariConfig config = new HikariConfig();
        config.setJdbcUrl("jdbc:postgresql://localhost/db");
        config.setMaximumPoolSize(10);
        // DP001: no setMaxLifetime call anywhere nearby.
        return new HikariDataSource(config);
    }
}
