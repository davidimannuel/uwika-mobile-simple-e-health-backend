
CREATE TABLE public.registrations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    number TEXT NOT NULL,
    patient_name TEXT NOT NULL,
    status TEXT NOT NULL,
    polyclinic TEXT NOT NULL,
    doctor_name TEXT NOT NULL,
    arrival_time TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);