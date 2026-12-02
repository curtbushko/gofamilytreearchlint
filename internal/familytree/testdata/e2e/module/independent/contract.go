package independent

import "example.test/fixtures/governed/task"

type Contract interface{ Use(task.Task) }
