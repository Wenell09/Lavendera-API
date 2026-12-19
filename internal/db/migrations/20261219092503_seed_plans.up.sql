INSERT INTO plans (code, name, description, price_monthly, price_yearly, limits, features, is_active)
VALUES
(
    'FREE',
    'Free Starter',
    'Cocok untuk laundry rumahan atau baru merintis dengan 1 outlet.',
    0,
    0,
    '{"max_outlets": 1, "max_users": 2, "max_services": 15, "max_orders_monthly": 200}'::jsonb,
    '{"financial_report": false, "discounts": false, "public_order": false, "outlet_payment_method": false, "audit_logs": false, "auto_notifications": false}'::jsonb,
    TRUE
),
(
    'PRO',
    'Pro Business',
    'Untuk UMKM laundry aktif dan berkembang dengan hingga 5 outlet.',
    99000,
    990000,
    '{"max_outlets": 5, "max_users": 15, "max_services": -1, "max_orders_monthly": -1}'::jsonb,
    '{"financial_report": true, "discounts": true, "public_order": true, "outlet_payment_method": true, "audit_logs": false, "auto_notifications": true}'::jsonb,
    TRUE
),
(
    'ENTERPRISE',
    'Enterprise',
    'Untuk jaringan atau franchise laundry skala besar dengan akses penuh tanpa batas.',
    249000,
    2490000,
    '{"max_outlets": -1, "max_users": -1, "max_services": -1, "max_orders_monthly": -1}'::jsonb,
    '{"financial_report": true, "discounts": true, "public_order": true, "outlet_payment_method": true, "audit_logs": true, "auto_notifications": true}'::jsonb,
    TRUE
)
ON CONFLICT (code) DO NOTHING;
