CREATE TABLE public.tasks (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    project_id bigint NOT NULL REFERENCES public.projects (id),
    title text NOT NULL,
    completed boolean NOT NULL DEFAULT false
);
