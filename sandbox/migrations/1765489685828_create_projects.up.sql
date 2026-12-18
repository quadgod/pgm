CREATE TABLE public.projects (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    owner_id bigint NOT NULL REFERENCES public.users (id),
    name text NOT NULL,
    UNIQUE (owner_id, name)
);
