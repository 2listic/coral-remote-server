const assert = require('node:assert/strict');
const { readFileSync } = require('node:fs');
const { join } = require('node:path');
const test = require('node:test');
const { runInNewContext } = require('node:vm');

const source = readFileSync(join(__dirname, '../static/js/projects.js'), 'utf8');
const context = { window: {} };
runInNewContext(source, context);
const { filterProjects } = context;

const projects = [
    { name: 'Airflow sweep', description: 'First pass', owner: { username: 'River' } },
    { name: 'Beam model', description: 'Refinement '.repeat(15) + 'Elastic mode', owner: { username: 'Delta' } },
    { name: 'Blank notes', description: null, owner: null },
];

test('project search matches name, complete description, and owner', () => {
    assert.deepEqual(filterProjects(projects, '  AIRFLOW  '), [projects[0]]);
    assert.deepEqual(filterProjects(projects, 'elastic mode'), [projects[1]]);
    assert.deepEqual(filterProjects(projects, ' DELTA '), [projects[1]]);
});

test('empty query restores the projects and no match returns an empty list', () => {
    assert.deepEqual(filterProjects(projects, '    '), projects);
    assert.deepEqual(filterProjects(projects, 'unmatched'), []);
    assert.deepEqual(filterProjects([], 'matching'), []);
});
