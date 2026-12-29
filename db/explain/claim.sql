explain (analyze, costs off, timing off)
select id, kind from jobs
where status = 'waiting'
order by id
limit 1
for update skip locked;