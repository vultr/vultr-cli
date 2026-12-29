// Package blockstorage provides the block storage functionality for
// the CLI
package blockstorage

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/vultr/govultr/v3"
	"github.com/vultr/vultr-cli/v3/cmd/printer"
	"github.com/vultr/vultr-cli/v3/cmd/utils"
	"github.com/vultr/vultr-cli/v3/pkg/cli"
)

var (
	attachLong    = `Attaches a block storage resource to a specified instance`
	attachExample = `
	#Full example
	vultr-cli block-storage attach 67181686-5455-4ebb-81eb-7299f3506e2c --instance=a7898453-dd9e-4b47-bdab-9dd7a3448f1f

	#Shortened with aliased commands
	vultr-cli bs a 67181686-5455-4ebb-81eb-7299f3506e2c -i=a7898453-dd9e-4b47-bdab-9dd7a3448f1f
	`

	createLong    = `Create a new block storage resource in a specified region`
	createExample = `
	#Full example
	vultr-cli block-storage create --region='lax' --size=10 --label='your-label'

	#Full example with block-type
	vultr-cli block-storage create --region='lax' --size=10 --block-type='high_perf'

	#Shortened with aliased commands
	vultr-cli bs c -r='lax' -s=10 -l='your-label'

	#Shortened with aliased commands and block-type
	vultr-cli bs c -r='lax' -s=10 -b='high_perf'
	`

	deleteLong    = `Delete a block storage resource`
	deleteExample = `
	#Full example
	vultr-cli block-storage delete 67181686-5455-4ebb-81eb-7299f3506e2c

	#Shortened with aliased commands
	vultr-cli bs d 67181686-5455-4ebb-81eb-7299f3506e2c
	`

	detachLong    = `Detach a block storage resource from an instance`
	detachExample = `
	#Full example
	vultr-cli block-storage detach 67181686-5455-4ebb-81eb-7299f3506e2c

	#Shortened with aliased commands
	vultr-cli bs detach 67181686-5455-4ebb-81eb-7299f3506e2c
	`

	labelLong    = `Set a label for a block storage resource`
	labelExample = `
	#Full example
	vultr-cli block-storage label 67181686-5455-4ebb-81eb-7299f3506e2c --label="Example Label"

	#Shortened with aliased commands
	vultr-cli bs label 67181686-5455-4ebb-81eb-7299f3506e2c -l="Example Label"
	`

	listLong    = `Retrieves a list of active block storage resources`
	listExample = `
	#Full example
	vultr-cli block-storage list

	#Shortened with aliased commands
	vultr-cli bs l
	`

	getLong    = `Retrieves a specified block storage resource`
	getExample = `
	#Full example
	vultr-cli block-storage get 67181686-5455-4ebb-81eb-7299f3506e2c

	#Shortened with aliased commands
	vultr-cli bs g 67181686-5455-4ebb-81eb-7299f3506e2c
	`

	resizeLong    = `Resizes a specified block storage resource`
	resizeExample = `
	#Full example
	vultr-cli block-storage resize 67181686-5455-4ebb-81eb-7299f3506e2c --size=20

	#Shortened with aliased commands
	vultr-cli bs r 67181686-5455-4ebb-81eb-7299f3506e2c -s=20
	`
)

// NewCmdBlockStorage provides the command for block storage to the CLI
func NewCmdBlockStorage(base *cli.Base) *cobra.Command { //nolint:gocyclo
	o := &options{Base: base}

	cmd := &cobra.Command{
		Use:     "block-storage",
		Aliases: []string{"bs"},
		Short:   "Commands to manage block storage",
		Long:    `block-storage is used to interact with the block-storage api`,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			utils.SetOptions(o.Base, cmd, args)
			if !o.Base.HasAuth() {
				return errors.New(utils.APIKeyError)
			}
			return nil
		},
	}

	// List
	list := &cobra.Command{
		Use:     "list",
		Short:   "List block storage",
		Aliases: []string{"l"},
		Long:    listLong,
		Example: listExample,
		RunE: func(cmd *cobra.Command, args []string) error {
			o.Base.Options = utils.GetPaging(cmd)
			bss, meta, err := o.list()
			if err != nil {
				return fmt.Errorf("error retrieving block storage list : %v", err)
			}

			data := &BlockStoragesPrinter{BlockStorages: bss, Meta: meta}
			o.Base.Printer.Display(data, nil)

			return nil
		},
	}

	list.Flags().StringP("cursor", "c", "", "(optional) cursor for paging.")
	list.Flags().IntP(
		"per-page",
		"p",
		utils.PerPageDefault,
		fmt.Sprintf(
			"(optional) Number of items requested per page. Default is %d and Max is 500.",
			utils.PerPageDefault,
		),
	)

	// Get
	get := &cobra.Command{
		Use:     "get <Block Storage ID>",
		Short:   "Retrieve a block storage",
		Aliases: []string{"g"},
		Long:    getLong,
		Example: getExample,
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) < 1 {
				return errors.New("please provide a block storage ID")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			bs, err := o.get()
			if err != nil {
				return fmt.Errorf("error retrieving block storage : %v", err)
			}

			data := &BlockStoragePrinter{BlockStorage: bs}
			o.Base.Printer.Display(data, nil)

			return nil
		},
	}

	// Create
	create := &cobra.Command{
		Use:     "create",
		Short:   "Create a new block storage",
		Aliases: []string{"c"},
		Long:    createLong,
		Example: createExample,
		RunE: func(cmd *cobra.Command, args []string) error {
			reg, errRg := cmd.Flags().GetString("region")
			if errRg != nil {
				return fmt.Errorf("error parsing 'region' flag for block storage create : %v", errRg)
			}

			size, errSz := cmd.Flags().GetInt("size")
			if errSz != nil {
				return fmt.Errorf("error parsing 'size' flag for block storage create : %v", errSz)
			}

			label, errLa := cmd.Flags().GetString("label")
			if errLa != nil {
				return fmt.Errorf("error parsing 'label' flag for block storage create : %v", errLa)
			}

			blockType, errBt := cmd.Flags().GetString("block-type")
			if errBt != nil {
				return fmt.Errorf("error parsing 'block-type' flag for block storage create : %v", errBt)
			}

			blockOSID, errOS := cmd.Flags().GetInt("os-id")
			if errOS != nil {
				return fmt.Errorf("error parsing 'os-id' flag for block storage create : %v", errOS)
			}

			blockSnapshotID, errSID := cmd.Flags().GetString("snapshot-id")
			if errSID != nil {
				return fmt.Errorf("error parsing 'snapshot-id' flag for block storage create : %v", errSID)
			}

			blockBootable, errBt := cmd.Flags().GetBool("bootable")
			if errBt != nil {
				return fmt.Errorf("error parsing 'bootable' flag for block storage create : %v", errBt)
			}

			o.CreateReq = &govultr.BlockStorageCreate{
				Region:     reg,
				SizeGB:     size,
				Label:      label,
				BlockType:  blockType,
				OSID:       blockOSID,
				SnapshotID: blockSnapshotID,
				Bootable:   &blockBootable,
			}

			bs, err := o.create()
			if err != nil {
				return fmt.Errorf("error creating block storage : %v", err)
			}

			data := &BlockStoragePrinter{BlockStorage: bs}
			o.Base.Printer.Display(data, nil)

			return nil
		},
	}

	create.Flags().StringP("region", "r", "", "ID of the region in which to create the block storage")
	if err := create.MarkFlagRequired("region"); err != nil {
		fmt.Printf("error marking block storage create 'region' flag required: %v\n", err)
		os.Exit(1)
	}

	create.Flags().IntP("size", "s", 0, "size of the block storage you want to create")
	if err := create.MarkFlagRequired("size"); err != nil {
		fmt.Printf("error marking block storage create 'size' flag required: %v\n", err)
		os.Exit(1)
	}

	create.Flags().StringP("label", "l", "", "label you want to give the block storage")

	create.Flags().StringP(
		"block-type",
		"b",
		"",
		`(optional) Block type you want to give the block storage.
		Possible values: 'high_perf', 'storage_opt'. Currently defaults to 'high_perf'.`,
	)

	create.Flags().Bool("bootable", false, "(Optional) Allows you to flag a block device as bootable.")
	create.Flags().Int("os-id", 0, "(Optional) OS ID to use for the bootable block device")

	create.Flags().String(
		"snapshot-id",
		"",
		"(Optional) Allows you to create a block device as a clone of an existing block snapshot.",
	)

	// Delete
	del := &cobra.Command{
		Use:     "delete <Block Storage ID>",
		Short:   "Delete a block storage",
		Aliases: []string{"d", "destroy"},
		Long:    deleteLong,
		Example: deleteExample,
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) < 1 {
				return errors.New("please provide a block storage ID")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := o.del(); err != nil {
				return fmt.Errorf("error deleting block storage : %v", err)
			}

			o.Base.Printer.Display(printer.Info("block storage has been deleted"), nil)

			return nil
		},
	}

	// Attach
	attach := &cobra.Command{
		Use:     "attach <Block Storage ID>",
		Short:   "Attach a block storage to an instance",
		Aliases: []string{"a"},
		Long:    attachLong,
		Example: attachExample,
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) < 1 {
				return errors.New("please provide a block storage ID")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			instance, errIe := cmd.Flags().GetString("instance")
			if errIe != nil {
				return fmt.Errorf("error parsing 'instance' flag for block storage attach : %v", errIe)
			}

			live, errLe := cmd.Flags().GetBool("live")
			if errLe != nil {
				return fmt.Errorf("error parsing 'live' flag for block storage attach : %v", errLe)
			}

			o.AttachReq = &govultr.BlockStorageAttach{
				InstanceID: instance,
				Live:       govultr.BoolToBoolPtr(live),
			}

			if err := o.attach(); err != nil {
				return fmt.Errorf("error attaching block storage : %v", err)
			}

			o.Base.Printer.Display(printer.Info("block storage has been attached"), nil)

			return nil
		},
	}

	attach.Flags().StringP("instance", "i", "", "instance ID to which to attach the block storage")
	if err := attach.MarkFlagRequired("instance"); err != nil {
		fmt.Printf("error marking block storage attach 'instance' flag required: %v\n", err)
		os.Exit(1)
	}

	attach.Flags().Bool("live", false, "attach block storage without restarting the instance")

	// Detach
	detach := &cobra.Command{
		Use:     "detach <Block Storage ID>",
		Short:   "Detach a block storage from an instance",
		Long:    detachLong,
		Example: detachExample,
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) < 1 {
				return errors.New("please provide a block storage ID")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			live, errLe := cmd.Flags().GetBool("live")
			if errLe != nil {
				return fmt.Errorf("error parsing 'live' flag for block storage detach : %v", errLe)
			}

			o.DetachReq = &govultr.BlockStorageDetach{
				Live: govultr.BoolToBoolPtr(live),
			}

			if err := o.detach(); err != nil {
				return fmt.Errorf("error detaching block storage : %v", err)
			}

			o.Base.Printer.Display(printer.Info("block storage has been detached"), nil)

			return nil
		},
	}

	detach.Flags().Bool("live", false, "detach block storage without restarting the instance")

	// Label
	label := &cobra.Command{
		Use:     "label <Block Storage ID>",
		Short:   "Label a block storage",
		Long:    labelLong,
		Example: labelExample,
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) < 1 {
				return errors.New("please provide a block storage ID")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			label, errLl := cmd.Flags().GetString("label")
			if errLl != nil {
				return fmt.Errorf("error parsing 'label' flag for block storage : %v", errLl)
			}

			o.UpdateReq = &govultr.BlockStorageUpdate{
				Label: label,
			}

			if err := o.update(); err != nil {
				return fmt.Errorf("error updating block storage label : %v", err)
			}

			o.Base.Printer.Display(printer.Info("block storage label has been updated"), nil)

			return nil
		},
	}

	label.Flags().StringP("label", "l", "", "the label to apply to the block storage")
	if err := label.MarkFlagRequired("label"); err != nil {
		fmt.Printf("error marking block storage label set 'label' flag required: %v\n", err)
		os.Exit(1)
	}

	// Resize
	resize := &cobra.Command{
		Use:     "resize <Block Storage ID>",
		Short:   "Resize a block storage",
		Aliases: []string{"r"},
		Long:    resizeLong,
		Example: resizeExample,
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) < 1 {
				return errors.New("please provide a block storage ID")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			size, errSz := cmd.Flags().GetInt("size")
			if errSz != nil {
				return fmt.Errorf("error parsing 'size' flag for block storage resize : %v", errSz)
			}

			o.UpdateReq = &govultr.BlockStorageUpdate{
				SizeGB: size,
			}

			if err := o.update(); err != nil {
				return fmt.Errorf("error resizing block storage : %v", err)
			}

			o.Base.Printer.Display(printer.Info("block storage has been resized"), nil)

			return nil
		},
	}

	resize.Flags().IntP("size", "s", 0, "size you want your block storage to be")
	if err := resize.MarkFlagRequired("size"); err != nil {
		fmt.Printf("error marking block storage resize 'size' flag required: %v\n", err)
		os.Exit(1)
	}

	cmd.AddCommand(
		list,
		get,
		create,
		del,
		label,
		attach,
		detach,
		resize,
	)

	return cmd
}

type options struct {
	Base      *cli.Base
	CreateReq *govultr.BlockStorageCreate
	UpdateReq *govultr.BlockStorageUpdate
	AttachReq *govultr.BlockStorageAttach
	DetachReq *govultr.BlockStorageDetach
}

func (o *options) list() ([]govultr.BlockStorage, *govultr.Meta, error) {
	bs, meta, _, err := o.Base.Client.BlockStorage.List(o.Base.Context, o.Base.Options)
	return bs, meta, err
}

func (o *options) get() (*govultr.BlockStorage, error) {
	bs, _, err := o.Base.Client.BlockStorage.Get(o.Base.Context, o.Base.Args[0])
	return bs, err
}

func (o *options) create() (*govultr.BlockStorage, error) {
	bs, _, err := o.Base.Client.BlockStorage.Create(o.Base.Context, o.CreateReq)
	return bs, err
}

func (o *options) del() error {
	return o.Base.Client.BlockStorage.Delete(o.Base.Context, o.Base.Args[0])
}

func (o *options) update() error {
	return o.Base.Client.BlockStorage.Update(o.Base.Context, o.Base.Args[0], o.UpdateReq)
}

func (o *options) attach() error {
	return o.Base.Client.BlockStorage.Attach(o.Base.Context, o.Base.Args[0], o.AttachReq)
}

func (o *options) detach() error {
	return o.Base.Client.BlockStorage.Detach(o.Base.Context, o.Base.Args[0], o.DetachReq)
}
