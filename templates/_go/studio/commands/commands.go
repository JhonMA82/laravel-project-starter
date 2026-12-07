package commands

import laravel "go.laravel.com"

var All = []laravel.Command{
	&Inspire{},
	&MakePage{},
	&MakeModule{},
	&MakeResource{},
	&MakeDashboard{},
	&StarterAdmin{},
	&StorageInventory{},
}
