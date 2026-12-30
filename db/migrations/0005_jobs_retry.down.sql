drop index jobs_run_at_id_idx;

update jobs set status = 'waiting' where status = 'dead';

alter table jobs
    drop constraint job_status_check,
    add constraint jobs_status_check check (status in ('waiting', 'running'));

alter table jobs
    drop column attempts,
    drop column run_at,
    drop column claimed_at,
    drop column last_error;