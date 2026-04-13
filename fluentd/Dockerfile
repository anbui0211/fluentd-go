FROM fluent/fluentd:v1.16-1

# Install as root to add config
USER root

# Copy configuration
COPY fluent.conf /fluentd/etc/fluent.conf

# Switch back to fluent user for security
USER fluent

# Expose forward protocol port
EXPOSE 24224
