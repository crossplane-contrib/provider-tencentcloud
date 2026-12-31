package controller

import (
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/crossplane/upjet/pkg/controller"

	joinshareunitinvitationoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/accept/joinshareunitinvitationoperation"
	extratemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/address/extratemplate"
	authorizationoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/advisor/authorizationoperation"
	sandboxinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ags/sandboxinstance"
	sandboxtool "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ags/sandboxtool"
	healthchecktemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/alb/healthchecktemplate"
	listener "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/alb/listener"
	listeneradditionalcertificateattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/alb/listeneradditionalcertificateattachment"
	loadbalancer "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/alb/loadbalancer"
	loadbalancerbandwidthpackageattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/alb/loadbalancerbandwidthpackageattachment"
	rule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/alb/rule"
	targetgroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/alb/targetgroup"
	targetgrouptarget "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/alb/targetgrouptarget"
	bgpinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/antiddos/bgpinstance"
	ccblackwhiteip "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/antiddos/ccblackwhiteip"
	ccprecisionpolicy "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/antiddos/ccprecisionpolicy"
	ddosblackwhiteip "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/antiddos/ddosblackwhiteip"
	ddosgeoipblockconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/antiddos/ddosgeoipblockconfig"
	ddosspeedlimitconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/antiddos/ddosspeedlimitconfig"
	defaultalarmthreshold "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/antiddos/defaultalarmthreshold"
	ipalarmthresholdconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/antiddos/ipalarmthresholdconfig"
	packetfilterconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/antiddos/packetfilterconfig"
	portaclconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/antiddos/portaclconfig"
	protection "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/antiddos/protection"
	protectionpolicy "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/antiddos/protectionpolicy"
	protectionresource "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/antiddos/protectionresource"
	schedulingdomainusername "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/antiddos/schedulingdomainusername"
	gatewayapiapp "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/api/gatewayapiapp"
	gatewayapiappattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/api/gatewayapiappattachment"
	gatewayapidoc "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/api/gatewayapidoc"
	gatewayimportopenapi "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/api/gatewayimportopenapi"
	gatewayplugin "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/api/gatewayplugin"
	gatewaypluginattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/api/gatewaypluginattachment"
	gatewayupdateapiappkey "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/api/gatewayupdateapiappkey"
	gatewayupdateservice "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/api/gatewayupdateservice"
	gatewayupstream "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/api/gatewayupstream"
	api "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/apigateway/api"
	apikey "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/apigateway/apikey"
	apikeyattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/apigateway/apikeyattachment"
	customdomain "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/apigateway/customdomain"
	ipstrategy "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/apigateway/ipstrategy"
	service "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/apigateway/service"
	servicerelease "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/apigateway/servicerelease"
	strategyattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/apigateway/strategyattachment"
	usageplan "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/apigateway/usageplan"
	usageplanattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/apigateway/usageplanattachment"
	applicationconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/apm/applicationconfig"
	associationconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/apm/associationconfig"
	instance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/apm/instance"
	prometheusrule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/apm/prometheusrule"
	sampleconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/apm/sampleconfig"
	attachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/as/attachment"
	completelifecycle "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/as/completelifecycle"
	executescalingpolicy "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/as/executescalingpolicy"
	lifecyclehook "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/as/lifecyclehook"
	loadbalanceras "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/as/loadbalancer"
	notification "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/as/notification"
	protectinstances "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/as/protectinstances"
	removeinstances "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/as/removeinstances"
	scaleininstances "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/as/scaleininstances"
	scaleoutinstances "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/as/scaleoutinstances"
	scalingconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/as/scalingconfig"
	scalinggroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/as/scalinggroup"
	scalinggroupstatusconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/as/scalinggroupstatusconfig"
	scalingpolicy "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/as/scalingpolicy"
	schedule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/as/schedule"
	startinstancerefresh "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/as/startinstancerefresh"
	startinstances "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/as/startinstances"
	stopinstances "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/as/stopinstances"
	track "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/audit/track"
	applyaccountbaselines "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/batch/applyaccountbaselines"
	disasterrecoveryprotectgroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/bdrc/disasterrecoveryprotectgroup"
	disasterrecoverysitepair "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/bdrc/disasterrecoverysitepair"
	disasterrecoveryvpcmapping "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/bdrc/disasterrecoveryvpcmapping"
	instancecopypair "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/bdrc/instancecopypair"
	securitygroupmapping "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/bdrc/securitygroupmapping"
	accesswhitelistconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/bh/accesswhitelistconfig"
	accesswhitelistrule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/bh/accesswhitelistrule"
	acl "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/bh/acl"
	assetsyncflagconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/bh/assetsyncflagconfig"
	assetsyncjoboperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/bh/assetsyncjoboperation"
	authmodeconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/bh/authmodeconfig"
	binddeviceaccountkubeconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/bh/binddeviceaccountkubeconfig"
	binddeviceresource "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/bh/binddeviceresource"
	device "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/bh/device"
	reconnectionsettingconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/bh/reconnectionsettingconfig"
	resource "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/bh/resource"
	syncdevicestoioaoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/bh/syncdevicestoioaoperation"
	user "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/bh/user"
	userdirectory "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/bh/userdirectory"
	usergroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/bh/usergroup"
	usersynctaskoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/bh/usersynctaskoperation"
	datasource "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/bi/datasource"
	datasourcecloud "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/bi/datasourcecloud"
	embedintervalapply "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/bi/embedintervalapply"
	embedtokenapply "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/bi/embedtokenapply"
	project "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/bi/project"
	projectuserrole "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/bi/projectuserrole"
	userrole "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/bi/userrole"
	allocationtag "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/billing/allocationtag"
	budget "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/billing/budget"
	instancebilling "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/billing/instance"
	accesskey "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cam/accesskey"
	group "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cam/group"
	groupmembership "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cam/groupmembership"
	grouppolicyattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cam/grouppolicyattachment"
	messagereceiver "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cam/messagereceiver"
	mfaflag "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cam/mfaflag"
	oidcsso "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cam/oidcsso"
	policy "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cam/policy"
	policybyid "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cam/policybyid"
	policyversion "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cam/policyversion"
	role "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cam/role"
	rolebyid "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cam/rolebyid"
	rolepermissionboundaryattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cam/rolepermissionboundaryattachment"
	rolepolicyattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cam/rolepolicyattachment"
	rolepolicyattachmentbyid "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cam/rolepolicyattachmentbyid"
	rolesso "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cam/rolesso"
	samlprovider "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cam/samlprovider"
	servicelinkedrole "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cam/servicelinkedrole"
	setpolicyversionconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cam/setpolicyversionconfig"
	tagroleattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cam/tagroleattachment"
	updatepasswordruleconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cam/updatepasswordruleconfig"
	usercam "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cam/user"
	userpermissionboundaryattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cam/userpermissionboundaryattachment"
	userpolicyattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cam/userpolicyattachment"
	usersamlconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cam/usersamlconfig"
	userwo "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cam/userwo"
	infointernational "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/captcha/infointernational"
	ipwhitelistinternational "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/captcha/ipwhitelistinternational"
	taskset "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cat/taskset"
	copysnapshotcrossregion "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cbs/copysnapshotcrossregion"
	diskbackup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cbs/diskbackup"
	diskbackuprollbackoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cbs/diskbackuprollbackoperation"
	disksecurityconfiguration "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cbs/disksecurityconfiguration"
	snapshot "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cbs/snapshot"
	snapshotpolicy "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cbs/snapshotpolicy"
	snapshotpolicyattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cbs/snapshotpolicyattachment"
	snapshotsharepermission "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cbs/snapshotsharepermission"
	storage "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cbs/storage"
	storageattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cbs/storageattachment"
	storageset "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cbs/storageset"
	storagesetattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cbs/storagesetattachment"
	attachmentccn "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ccn/attachment"
	attachmentv2 "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ccn/attachmentv2"
	bandwidthlimit "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ccn/bandwidthlimit"
	ccn "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ccn/ccn"
	instancesacceptattach "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ccn/instancesacceptattach"
	instancesrejectattach "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ccn/instancesrejectattach"
	instancesresetattach "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ccn/instancesresetattach"
	routes "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ccn/routes"
	routetable "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ccn/routetable"
	routetableassociateinstanceconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ccn/routetableassociateinstanceconfig"
	routetablebroadcastpolicies "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ccn/routetablebroadcastpolicies"
	routetableinputpolicies "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ccn/routetableinputpolicies"
	routetableselectionpolicies "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ccn/routetableselectionpolicies"
	startcpuexpand "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cdb/startcpuexpand"
	dedicatedcluster "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cdc/dedicatedcluster"
	dedicatedclusterimagecache "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cdc/dedicatedclusterimagecache"
	site "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cdc/site"
	instancecdh "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cdh/instance"
	domain "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cdn/domain"
	urlpurge "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cdn/urlpurge"
	urlpush "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cdn/urlpush"
	instancecdwdoris "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cdwdoris/instance"
	workloadgroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cdwdoris/workloadgroup"
	dbconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cdwpg/dbconfig"
	instancecdwpg "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cdwpg/instance"
	resetaccountpassword "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cdwpg/resetaccountpassword"
	restartinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cdwpg/restartinstance"
	userhba "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cdwpg/userhba"
	etcdinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cetcd/etcdinstance"
	etcdsnapshot "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cetcd/etcdsnapshot"
	etcdsnapshotpolicy "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cetcd/etcdsnapshotpolicy"
	accessgroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cfs/accessgroup"
	accessrule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cfs/accessrule"
	autosnapshotpolicy "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cfs/autosnapshotpolicy"
	autosnapshotpolicyattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cfs/autosnapshotpolicyattachment"
	filesystem "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cfs/filesystem"
	signupcfsservice "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cfs/signupcfsservice"
	snapshotcfs "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cfs/snapshot"
	userquota "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cfs/userquota"
	addresstemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cfw/addresstemplate"
	blockignore "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cfw/blockignore"
	clusterfwbypassconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cfw/clusterfwbypassconfig"
	clusternatfwswitch "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cfw/clusternatfwswitch"
	clustervpcfwswitch "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cfw/clustervpcfwswitch"
	edgefirewallswitch "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cfw/edgefirewallswitch"
	edgepolicy "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cfw/edgepolicy"
	edgepolicyorderconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cfw/edgepolicyorderconfig"
	ipsmodeswitch "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cfw/ipsmodeswitch"
	natfirewallswitch "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cfw/natfirewallswitch"
	natinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cfw/natinstance"
	natpolicy "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cfw/natpolicy"
	natpolicyorderconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cfw/natpolicyorderconfig"
	syncasset "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cfw/syncasset"
	syncroute "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cfw/syncroute"
	vpcfirewallswitch "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cfw/vpcfirewallswitch"
	vpcinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cfw/vpcinstance"
	vpcpolicy "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cfw/vpcpolicy"
	vpcpolicyorderconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cfw/vpcpolicyorderconfig"
	accessgroupchdfs "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/chdfs/accessgroup"
	accessrulechdfs "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/chdfs/accessrule"
	filesystemchdfs "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/chdfs/filesystem"
	lifecyclerule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/chdfs/lifecyclerule"
	mountpoint "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/chdfs/mountpoint"
	mountpointattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/chdfs/mountpointattachment"
	bucketattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ci/bucketattachment"
	bucketpicstyle "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ci/bucketpicstyle"
	guetzli "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ci/guetzli"
	hotlink "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ci/hotlink"
	mediaanimationtemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ci/mediaanimationtemplate"
	mediaconcattemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ci/mediaconcattemplate"
	mediapicprocesstemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ci/mediapicprocesstemplate"
	mediasmartcovertemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ci/mediasmartcovertemplate"
	mediasnapshottemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ci/mediasnapshottemplate"
	mediaspeechrecognitiontemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ci/mediaspeechrecognitiontemplate"
	mediasuperresolutiontemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ci/mediasuperresolutiontemplate"
	mediatranscodeprotemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ci/mediatranscodeprotemplate"
	mediatranscodetemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ci/mediatranscodetemplate"
	mediattstemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ci/mediattstemplate"
	mediavideomontagetemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ci/mediavideomontagetemplate"
	mediavideoprocesstemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ci/mediavideoprocesstemplate"
	mediavoiceseparatetemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ci/mediavoiceseparatetemplate"
	mediawatermarktemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ci/mediawatermarktemplate"
	originalimageprotection "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ci/originalimageprotection"
	usergroupciam "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ciam/usergroup"
	userstore "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ciam/userstore"
	aclrule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ckafka/aclrule"
	connectresource "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ckafka/connectresource"
	consumergroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ckafka/consumergroup"
	consumergroupmodifyoffset "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ckafka/consumergroupmodifyoffset"
	datahubtask "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ckafka/datahubtask"
	datahubtopic "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ckafka/datahubtopic"
	renewinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ckafka/renewinstance"
	route "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ckafka/route"
	systemmaintenancetimeconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ckafka/systemmaintenancetimeconfig"
	elasticpublicipv6 "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/classic/elasticpublicipv6"
	albserverattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/clb/albserverattachment"
	attachmentclb "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/clb/attachment"
	clslogattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/clb/clslogattachment"
	customizedconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/clb/customizedconfig"
	customizedconfigattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/clb/customizedconfigattachment"
	customizedconfigv2 "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/clb/customizedconfigv2"
	functiontargetsattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/clb/functiontargetsattachment"
	instanceclb "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/clb/instance"
	instancemixiptargetconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/clb/instancemixiptargetconfig"
	instanceslaconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/clb/instanceslaconfig"
	lb "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/clb/lb"
	listenerclb "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/clb/listener"
	listenerdefaultdomain "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/clb/listenerdefaultdomain"
	listenerrule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/clb/listenerrule"
	logset "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/clb/logset"
	logtopic "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/clb/logtopic"
	redirection "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/clb/redirection"
	replacecertforlbs "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/clb/replacecertforlbs"
	securitygroupattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/clb/securitygroupattachment"
	snatip "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/clb/snatip"
	targetgroupclb "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/clb/targetgroup"
	targetgroupattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/clb/targetgroupattachment"
	targetgroupattachmentset "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/clb/targetgroupattachmentset"
	targetgroupinstanceattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/clb/targetgroupinstanceattachment"
	account "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/clickhouse/account"
	accountpermission "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/clickhouse/accountpermission"
	backup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/clickhouse/backup"
	backupstrategy "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/clickhouse/backupstrategy"
	deletebackupdata "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/clickhouse/deletebackupdata"
	instanceclickhouse "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/clickhouse/instance"
	keyvalconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/clickhouse/keyvalconfig"
	recoverbackupjob "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/clickhouse/recoverbackupjob"
	xmlconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/clickhouse/xmlconfig"
	alarm "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cls/alarm"
	alarmnotice "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cls/alarmnotice"
	ckafkaconsumer "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cls/ckafkaconsumer"
	cloudproductlogtask "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cls/cloudproductlogtask"
	cloudproductlogtaskv2 "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cls/cloudproductlogtaskv2"
	config "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cls/config"
	configattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cls/configattachment"
	configextra "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cls/configextra"
	console "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cls/console"
	cosrecharge "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cls/cosrecharge"
	cosshipper "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cls/cosshipper"
	dashboard "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cls/dashboard"
	datatransform "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cls/datatransform"
	delivertask "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cls/delivertask"
	dlcdeliver "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cls/dlcdeliver"
	export "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cls/export"
	index "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cls/index"
	kafkaconsumer "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cls/kafkaconsumer"
	kafkarecharge "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cls/kafkarecharge"
	logsetcls "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cls/logset"
	machinegroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cls/machinegroup"
	metricsubscribe "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cls/metricsubscribe"
	noticecontent "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cls/noticecontent"
	openserviceoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cls/openserviceoperation"
	remotewritetask "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cls/remotewritetask"
	scheduledsql "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cls/scheduledsql"
	splunkdeliver "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cls/splunkdeliver"
	topic "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cls/topic"
	webcallback "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cls/webcallback"
	llmmodelservice "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cngw/llmmodelservice"
	aggregatecompliancepack "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/config/aggregatecompliancepack"
	aggregateconfigrule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/config/aggregateconfigrule"
	aggregator "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/config/aggregator"
	alarmpolicy "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/config/alarmpolicy"
	compliancepack "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/config/compliancepack"
	deliverconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/config/deliverconfig"
	recorderconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/config/recorderconfig"
	remediation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/config/remediation"
	ruleconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/config/rule"
	startconfigruleevaluationoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/config/startconfigruleevaluationoperation"
	updateaggregateconfigdeliver "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/config/updateaggregateconfigdeliver"
	updateconfigdeliver "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/config/updateconfigdeliver"
	cluster "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/container/cluster"
	clusterinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/container/clusterinstance"
	accountfactorybaselineconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/controlcenter/accountfactorybaselineconfig"
	batch "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cos/batch"
	bucket "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cos/bucket"
	bucketdomaincertificateattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cos/bucketdomaincertificateattachment"
	bucketgenerateinventoryimmediatelyoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cos/bucketgenerateinventoryimmediatelyoperation"
	bucketinventory "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cos/bucketinventory"
	bucketobject "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cos/bucketobject"
	bucketpolicy "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cos/bucketpolicy"
	bucketreferer "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cos/bucketreferer"
	bucketversion "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cos/bucketversion"
	objectabortmultipartuploadoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cos/objectabortmultipartuploadoperation"
	objectcopyoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cos/objectcopyoperation"
	objectdownloadoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cos/objectdownloadoperation"
	objectrestoreoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cos/objectrestoreoperation"
	vectorbucket "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cos/vectorbucket"
	vectorbucketpolicy "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cos/vectorbucketpolicy"
	vectorindex "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cos/vectorindex"
	riskcenter "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/csip/riskcenter"
	authenticatedomainowneroperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/css/authenticatedomainowneroperation"
	backupstream "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/css/backupstream"
	callbackruleattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/css/callbackruleattachment"
	callbacktemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/css/callbacktemplate"
	domaincss "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/css/domain"
	domainreferer "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/css/domainreferer"
	enableoptimalswitching "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/css/enableoptimalswitching"
	livetranscoderuleattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/css/livetranscoderuleattachment"
	livetranscodetemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/css/livetranscodetemplate"
	originstreaminfo "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/css/originstreaminfo"
	padruleattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/css/padruleattachment"
	padtemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/css/padtemplate"
	playauthkeyconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/css/playauthkeyconfig"
	playdomaincertattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/css/playdomaincertattachment"
	pullstreamtask "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/css/pullstreamtask"
	pullstreamtaskrestart "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/css/pullstreamtaskrestart"
	pushauthkeyconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/css/pushauthkeyconfig"
	recordruleattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/css/recordruleattachment"
	recordtemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/css/recordtemplate"
	snapshotruleattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/css/snapshotruleattachment"
	snapshottemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/css/snapshottemplate"
	startstreammonitor "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/css/startstreammonitor"
	streammonitor "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/css/streammonitor"
	timeshiftruleattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/css/timeshiftruleattachment"
	timeshifttemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/css/timeshifttemplate"
	watermark "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/css/watermark"
	watermarkruleattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/css/watermarkruleattachment"
	actiontimer "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cvm/actiontimer"
	chcconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cvm/chcconfig"
	exportimages "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cvm/exportimages"
	hpccluster "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cvm/hpccluster"
	image "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cvm/image"
	imagesharepermission "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cvm/imagesharepermission"
	importimage "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cvm/importimage"
	instancecvm "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cvm/instance"
	instanceset "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cvm/instanceset"
	keypair "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cvm/keypair"
	launchtemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cvm/launchtemplate"
	launchtemplatedefaultversion "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cvm/launchtemplatedefaultversion"
	launchtemplateversion "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cvm/launchtemplateversion"
	modifyinstancedisktype "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cvm/modifyinstancedisktype"
	placementgroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cvm/placementgroup"
	programfpgaimage "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cvm/programfpgaimage"
	rebootinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cvm/rebootinstance"
	renewhost "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cvm/renewhost"
	renewinstancecvm "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cvm/renewinstance"
	repairtaskcontroloperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cvm/repairtaskcontroloperation"
	reservedinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cvm/reservedinstance"
	resourcepoolpack "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cvm/resourcepoolpack"
	securitygroupattachmentcvm "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cvm/securitygroupattachment"
	syncimage "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cvm/syncimage"
	autoopenproversionconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cwp/autoopenproversionconfig"
	licensebindattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cwp/licensebindattachment"
	licenseorder "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cwp/licenseorder"
	accountcynosdb "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cynosdb/account"
	accountprivileges "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cynosdb/accountprivileges"
	auditlogfile "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cynosdb/auditlogfile"
	auditservice "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cynosdb/auditservice"
	backupconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cynosdb/backupconfig"
	binlogsavedays "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cynosdb/binlogsavedays"
	clsdelivery "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cynosdb/clsdelivery"
	clustercynosdb "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cynosdb/cluster"
	clusterdatabases "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cynosdb/clusterdatabases"
	clusterpasswordcomplexity "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cynosdb/clusterpasswordcomplexity"
	clusterresourcepackagesattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cynosdb/clusterresourcepackagesattachment"
	clusterslavezone "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cynosdb/clusterslavezone"
	clustertransparentencrypt "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cynosdb/clustertransparentencrypt"
	clusterv2 "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cynosdb/clusterv2"
	exportinstanceerrorlogs "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cynosdb/exportinstanceerrorlogs"
	exportinstanceslowqueries "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cynosdb/exportinstanceslowqueries"
	instanceparam "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cynosdb/instanceparam"
	isolateinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cynosdb/isolateinstance"
	libradbinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cynosdb/libradbinstance"
	paramtemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cynosdb/paramtemplate"
	proxy "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cynosdb/proxy"
	proxyendpoint "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cynosdb/proxyendpoint"
	readonlyinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cynosdb/readonlyinstance"
	readonlyinstanceexclusiveaccess "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cynosdb/readonlyinstanceexclusiveaccess"
	reloadproxynode "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cynosdb/reloadproxynode"
	resourcepackage "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cynosdb/resourcepackage"
	restartinstancecynosdb "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cynosdb/restartinstance"
	rollbackcluster "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cynosdb/rollbackcluster"
	securitygroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cynosdb/securitygroup"
	ssl "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cynosdb/ssl"
	upgradeproxyversion "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cynosdb/upgradeproxyversion"
	wan "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/cynosdb/wan"
	acldasb "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dasb/acl"
	assetsyncjoboperationdasb "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dasb/assetsyncjoboperation"
	binddeviceaccountpassword "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dasb/binddeviceaccountpassword"
	binddeviceaccountprivatekey "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dasb/binddeviceaccountprivatekey"
	binddeviceresourcedasb "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dasb/binddeviceresource"
	cmdtemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dasb/cmdtemplate"
	devicedasb "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dasb/device"
	deviceaccount "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dasb/deviceaccount"
	devicegroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dasb/devicegroup"
	devicegroupmembers "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dasb/devicegroupmembers"
	resetuser "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dasb/resetuser"
	resourcedasb "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dasb/resource"
	userdasb "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dasb/user"
	usergroupdasb "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dasb/usergroup"
	usergroupmembers "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dasb/usergroupmembers"
	analysisspace "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/databuddy/analysisspace"
	cchttppolicy "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dayu/cchttppolicy"
	cchttpspolicy "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dayu/cchttpspolicy"
	ccpolicyv2 "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dayu/ccpolicyv2"
	dayueip "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dayu/dayueip"
	ddosipattachmentv2 "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dayu/ddosipattachmentv2"
	ddospolicy "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dayu/ddospolicy"
	ddospolicyattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dayu/ddospolicyattachment"
	ddospolicycase "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dayu/ddospolicycase"
	ddospolicyv2 "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dayu/ddospolicyv2"
	l4rule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dayu/l4rule"
	l4rulev2 "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dayu/l4rulev2"
	l7rule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dayu/l7rule"
	l7rulev2 "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dayu/l7rulev2"
	dbdiagreporttask "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dbbrain/dbdiagreporttask"
	modifydiagdbinstanceoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dbbrain/modifydiagdbinstanceoperation"
	securityauditlogexporttask "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dbbrain/securityauditlogexporttask"
	sqlfilter "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dbbrain/sqlfilter"
	tdsqlauditlog "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dbbrain/tdsqlauditlog"
	dbcustomcluster "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dbdc/dbcustomcluster"
	dbcustomdisasterrecovergroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dbdc/dbcustomdisasterrecovergroup"
	dbcustomnode "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dbdc/dbcustomnode"
	nodetodbcustomclusterattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dbdc/nodetodbcustomclusterattachment"
	gateway "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dc/gateway"
	gatewayattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dc/gatewayattachment"
	gatewayccnroute "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dc/gatewayccnroute"
	instancedc "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dc/instance"
	internetaddress "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dc/internetaddress"
	internetaddressconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dc/internetaddressconfig"
	sharedcxconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dc/sharedcxconfig"
	accountprivilegesdcdb "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dcdb/accountprivileges"
	activatehourinstanceoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dcdb/activatehourinstanceoperation"
	canceldcnjoboperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dcdb/canceldcnjoboperation"
	dbinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dcdb/dbinstance"
	dbparameters "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dcdb/dbparameters"
	dbsyncmodeconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dcdb/dbsyncmodeconfig"
	dcdbaccount "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dcdb/dcdbaccount"
	encryptattributesconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dcdb/encryptattributesconfig"
	flushbinlogoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dcdb/flushbinlogoperation"
	hourdbinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dcdb/hourdbinstance"
	instanceconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dcdb/instanceconfig"
	isolatehourinstanceoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dcdb/isolatehourinstanceoperation"
	securitygroupattachmentdcdb "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dcdb/securitygroupattachment"
	switchdbinstancehaoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dcdb/switchdbinstancehaoperation"
	extraconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dcx/extraconfig"
	adduserstoworkgroupattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dlc/adduserstoworkgroupattachment"
	attachdatamaskpolicy "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dlc/attachdatamaskpolicy"
	attachuserpolicyattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dlc/attachuserpolicyattachment"
	attachuserpolicyoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dlc/attachuserpolicyoperation"
	attachworkgrouppolicyattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dlc/attachworkgrouppolicyattachment"
	attachworkgrouppolicyoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dlc/attachworkgrouppolicyoperation"
	bindworkgroupstouserattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dlc/bindworkgroupstouserattachment"
	dataengine "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dlc/dataengine"
	datamaskstrategy "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dlc/datamaskstrategy"
	datasourcehouseattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dlc/datasourcehouseattachment"
	detachuserpolicyoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dlc/detachuserpolicyoperation"
	detachworkgrouppolicyoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dlc/detachworkgrouppolicyoperation"
	metadatabase "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dlc/metadatabase"
	modifydataenginedescriptionoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dlc/modifydataenginedescriptionoperation"
	modifyusertypoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dlc/modifyusertypoperation"
	renewdataengineoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dlc/renewdataengineoperation"
	restartdataengineoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dlc/restartdataengineoperation"
	rollbackdataengineimageoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dlc/rollbackdataengineimageoperation"
	standardengineresourcegroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dlc/standardengineresourcegroup"
	standardengineresourcegroupconfiginfo "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dlc/standardengineresourcegroupconfiginfo"
	storelocationconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dlc/storelocationconfig"
	suspendresumedataengine "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dlc/suspendresumedataengine"
	switchdataengineimageoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dlc/switchdataengineimageoperation"
	updatedataengineconfigoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dlc/updatedataengineconfigoperation"
	updaterowfilteroperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dlc/updaterowfilteroperation"
	upgradedataengineimageoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dlc/upgradedataengineimageoperation"
	userdlc "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dlc/user"
	userdataengineconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dlc/userdataengineconfig"
	uservpcconnection "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dlc/uservpcconnection"
	workgroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dlc/workgroup"
	customline "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dnspod/customline"
	domainalias "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dnspod/domainalias"
	domaininstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dnspod/domaininstance"
	domainlock "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dnspod/domainlock"
	downloadsnapshotoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dnspod/downloadsnapshotoperation"
	linegroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dnspod/linegroup"
	modifydomainowneroperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dnspod/modifydomainowneroperation"
	modifyrecordgroupoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dnspod/modifyrecordgroupoperation"
	packagedomain "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dnspod/packagedomain"
	packageorder "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dnspod/packageorder"
	record "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dnspod/record"
	recordgroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dnspod/recordgroup"
	snapshotconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dnspod/snapshotconfig"
	comparetask "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dts/comparetask"
	comparetaskstopoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dts/comparetaskstopoperation"
	migratejob "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dts/migratejob"
	migratejobconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dts/migratejobconfig"
	migratejobresumeoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dts/migratejobresumeoperation"
	migratejobstartoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dts/migratejobstartoperation"
	migrateservice "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dts/migrateservice"
	synccheckjoboperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dts/synccheckjoboperation"
	syncconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dts/syncconfig"
	syncjob "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dts/syncjob"
	syncjobconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dts/syncjobconfig"
	syncjobcontinueoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dts/syncjobcontinueoperation"
	syncjobisolateoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dts/syncjobisolateoperation"
	syncjobpauseoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dts/syncjobpauseoperation"
	syncjobrecoveroperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dts/syncjobrecoveroperation"
	syncjobresizeoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dts/syncjobresizeoperation"
	syncjobresumeoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dts/syncjobresumeoperation"
	syncjobstartoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dts/syncjobstartoperation"
	syncjobstopoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/dts/syncjobstopoperation"
	eventbus "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/eb/eventbus"
	eventconnector "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/eb/eventconnector"
	eventrule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/eb/eventrule"
	eventtarget "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/eb/eventtarget"
	eventtransform "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/eb/eventtransform"
	putevents "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/eb/putevents"
	addresstransform "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/eip/addresstransform"
	normaladdressreturn "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/eip/normaladdressreturn"
	publicaddressadjust "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/eip/publicaddressadjust"
	clustereks "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/eks/cluster"
	containerinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/eks/containerinstance"
	publicipv6 "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/elastic/publicipv6"
	publicipv6attachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/elastic/publicipv6attachment"
	diagnose "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/elasticsearch/diagnose"
	diagnoseinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/elasticsearch/diagnoseinstance"
	indexelasticsearch "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/elasticsearch/index"
	instanceelasticsearch "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/elasticsearch/instance"
	logstash "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/elasticsearch/logstash"
	logstashpipeline "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/elasticsearch/logstashpipeline"
	restartinstanceoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/elasticsearch/restartinstanceoperation"
	restartkibanaoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/elasticsearch/restartkibanaoperation"
	restartlogstashinstanceoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/elasticsearch/restartlogstashinstanceoperation"
	restartnodesoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/elasticsearch/restartnodesoperation"
	securitygroupelasticsearch "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/elasticsearch/securitygroup"
	startlogstashpipelineoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/elasticsearch/startlogstashpipelineoperation"
	stoplogstashpipelineoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/elasticsearch/stoplogstashpipelineoperation"
	updatepluginsoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/elasticsearch/updatepluginsoperation"
	autoscalestrategy "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/emr/autoscalestrategy"
	bootscript "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/emr/bootscript"
	clusterv2emr "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/emr/clusterv2"
	deployyarnoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/emr/deployyarnoperation"
	emrcluster "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/emr/emrcluster"
	usermanager "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/emr/usermanager"
	yarn "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/emr/yarn"
	eni "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/eni/eni"
	eniattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/eni/eniattachment"
	ipv4address "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/eni/ipv4address"
	ipv6address "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/eni/ipv6address"
	sgattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/eni/sgattachment"
	audittrack "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/events/audittrack"
	accountgroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/fwm/accountgroup"
	cfwmanagedconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/fwm/cfwmanagedconfig"
	cfwshareroleconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/fwm/cfwshareroleconfig"
	edgeaclrule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/fwm/edgeaclrule"
	edgeaclruleorderconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/fwm/edgeaclruleorderconfig"
	membergroupconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/fwm/membergroupconfig"
	nataclrule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/fwm/nataclrule"
	nataclruleorderconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/fwm/nataclruleorderconfig"
	rulegroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/fwm/rulegroup"
	securitygrouprule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/fwm/securitygrouprule"
	securitygroupruleorderconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/fwm/securitygroupruleorderconfig"
	strategy "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/fwm/strategy"
	strategyorderconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/fwm/strategyorderconfig"
	vpcaclrule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/fwm/vpcaclrule"
	vpcaclruleorderconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/fwm/vpcaclruleorderconfig"
	acceleratearea "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ga2/acceleratearea"
	endpointgroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ga2/endpointgroup"
	forwardingpolicy "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ga2/forwardingpolicy"
	forwardingrule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ga2/forwardingrule"
	globalaccelerator "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ga2/globalaccelerator"
	globalacceleratoraclpolicy "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ga2/globalacceleratoraclpolicy"
	globalacceleratoraclrule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ga2/globalacceleratoraclrule"
	globalacceleratoraclruleset "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ga2/globalacceleratoraclruleset"
	listenerga2 "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ga2/listener"
	certificate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/gaap/certificate"
	customheader "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/gaap/customheader"
	domainerrorpage "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/gaap/domainerrorpage"
	globaldomain "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/gaap/globaldomain"
	globaldomaindns "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/gaap/globaldomaindns"
	httpdomain "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/gaap/httpdomain"
	httprule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/gaap/httprule"
	layer4listener "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/gaap/layer4listener"
	layer7listener "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/gaap/layer7listener"
	proxygaap "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/gaap/proxy"
	proxygroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/gaap/proxygroup"
	realserver "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/gaap/realserver"
	securitypolicy "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/gaap/securitypolicy"
	securityrule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/gaap/securityrule"
	instancegwlb "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/gwlb/instance"
	instanceassociatetargetgroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/gwlb/instanceassociatetargetgroup"
	targetgroupgwlb "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/gwlb/targetgroup"
	targetgroupregisterinstances "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/gwlb/targetgroupregisterinstances"
	vipeipattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ha/vipeipattachment"
	vipinstanceattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ha/vipinstanceattachment"
	centerexternalsamlidentityprovider "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/identity/centerexternalsamlidentityprovider"
	centergroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/identity/centergroup"
	centerroleassignment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/identity/centerroleassignment"
	centerroleconfiguration "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/identity/centerroleconfiguration"
	centerroleconfigurationpermissioncustompoliciesattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/identity/centerroleconfigurationpermissioncustompoliciesattachment"
	centerroleconfigurationpermissioncustompolicyattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/identity/centerroleconfigurationpermissioncustompolicyattachment"
	centerroleconfigurationpermissionpolicyattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/identity/centerroleconfigurationpermissionpolicyattachment"
	centerscimcredential "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/identity/centerscimcredential"
	centerscimcredentialstatusconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/identity/centerscimcredentialstatusconfig"
	centerscimsynchronizationstatus "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/identity/centerscimsynchronizationstatus"
	centeruser "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/identity/centeruser"
	centerusergroupattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/identity/centerusergroupattachment"
	centerusersyncprovisioning "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/identity/centerusersyncprovisioning"
	addresspool "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/igtm/addresspool"
	instanceigtm "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/igtm/instance"
	monitor "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/igtm/monitor"
	packageinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/igtm/packageinstance"
	packagetask "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/igtm/packagetask"
	strategyigtm "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/igtm/strategy"
	organizationmemberoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/invite/organizationmemberoperation"
	companydirectoryconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ioa/companydirectoryconfig"
	deliveryserver "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ioa/deliveryserver"
	deliverystrategy "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ioa/deliverystrategy"
	addressbandwidth "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ipv6/addressbandwidth"
	aclkafka "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/kafka/acl"
	instancekafka "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/kafka/instance"
	topickafka "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/kafka/topic"
	userkafka "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/kafka/user"
	cloudresourceattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/kms/cloudresourceattachment"
	externalkey "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/kms/externalkey"
	key "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/kms/key"
	overwritewhiteboxdevicefingerprints "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/kms/overwritewhiteboxdevicefingerprints"
	whiteboxkey "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/kms/whiteboxkey"
	addon "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/kubernetes/addon"
	addonconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/kubernetes/addonconfig"
	asscalinggroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/kubernetes/asscalinggroup"
	backupstoragelocation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/kubernetes/backupstoragelocation"
	cancelupgradeplanoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/kubernetes/cancelupgradeplanoperation"
	clusterextraargsconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/kubernetes/clusterextraargsconfig"
	clustermaintenancewindowandexclusion "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/kubernetes/clustermaintenancewindowandexclusion"
	clustermasterattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/kubernetes/clustermasterattachment"
	clusterrelease "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/kubernetes/clusterrelease"
	clusterrolloutsequencetagconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/kubernetes/clusterrolloutsequencetagconfig"
	clusterschedulerpolicyconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/kubernetes/clusterschedulerpolicyconfig"
	controlplanelog "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/kubernetes/controlplanelog"
	encryptionprotection "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/kubernetes/encryptionprotection"
	globalmaintenancewindowandexclusion "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/kubernetes/globalmaintenancewindowandexclusion"
	healthcheckpolicy "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/kubernetes/healthcheckpolicy"
	imagecache "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/kubernetes/imagecache"
	logconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/kubernetes/logconfig"
	nativenodepool "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/kubernetes/nativenodepool"
	rolloutsequence "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/kubernetes/rolloutsequence"
	serverlessnodepool "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/kubernetes/serverlessnodepool"
	userpermissions "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/kubernetes/userpermissions"
	applydiskbackup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/lighthouse/applydiskbackup"
	applyinstancesnapshot "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/lighthouse/applyinstancesnapshot"
	blueprint "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/lighthouse/blueprint"
	disk "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/lighthouse/disk"
	diskattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/lighthouse/diskattachment"
	diskbackuplighthouse "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/lighthouse/diskbackup"
	firewallrule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/lighthouse/firewallrule"
	firewalltemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/lighthouse/firewalltemplate"
	instancelighthouse "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/lighthouse/instance"
	keypairlighthouse "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/lighthouse/keypair"
	keypairattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/lighthouse/keypairattachment"
	rebootinstancelighthouse "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/lighthouse/rebootinstance"
	renewdisk "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/lighthouse/renewdisk"
	renewinstancelighthouse "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/lighthouse/renewinstance"
	shareblueprintacrossaccountattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/lighthouse/shareblueprintacrossaccountattachment"
	snapshotlighthouse "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/lighthouse/snapshot"
	startinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/lighthouse/startinstance"
	stopinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/lighthouse/stopinstance"
	hbaseinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/lite/hbaseinstance"
	projectmakers "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/makers/project"
	projectenvs "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/makers/projectenvs"
	zonecustomdomain "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/makers/zonecustomdomain"
	accountprivilegesmariadb "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mariadb/accountprivileges"
	backuptime "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mariadb/backuptime"
	canceldcnjob "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mariadb/canceldcnjob"
	dedicatedclusterdbinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mariadb/dedicatedclusterdbinstance"
	encryptattributes "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mariadb/encryptattributes"
	flushbinlog "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mariadb/flushbinlog"
	hourdbinstancemariadb "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mariadb/hourdbinstance"
	instancemariadb "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mariadb/instance"
	instanceconfigmariadb "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mariadb/instanceconfig"
	logfileretentionperiod "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mariadb/logfileretentionperiod"
	mariadbaccount "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mariadb/mariadbaccount"
	operatehourdbinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mariadb/operatehourdbinstance"
	parameters "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mariadb/parameters"
	renewinstancemariadb "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mariadb/renewinstance"
	restartinstancemariadb "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mariadb/restartinstance"
	securitygroups "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mariadb/securitygroups"
	switchha "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mariadb/switchha"
	streamliveinput "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mdl/streamliveinput"
	auditlogfilemongodb "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mongodb/auditlogfile"
	auditservicemongodb "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mongodb/auditservice"
	instancemongodb "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mongodb/instance"
	instanceaccount "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mongodb/instanceaccount"
	instancebackup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mongodb/instancebackup"
	instancebackupdownloadtask "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mongodb/instancebackupdownloadtask"
	instancebackuprule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mongodb/instancebackuprule"
	instanceparams "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mongodb/instanceparams"
	instancesrvconnection "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mongodb/instancesrvconnection"
	instancessl "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mongodb/instancessl"
	instancetransparentdataencryption "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mongodb/instancetransparentdataencryption"
	readonlyinstancemongodb "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mongodb/readonlyinstance"
	scaleupdbinstancecpu "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mongodb/scaleupdbinstancecpu"
	shardinginstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mongodb/shardinginstance"
	standbyinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mongodb/standbyinstance"
	alarmnoticemonitor "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/monitor/alarmnotice"
	alarmpolicymonitor "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/monitor/alarmpolicy"
	alarmpolicysetdefault "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/monitor/alarmpolicysetdefault"
	bindingobject "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/monitor/bindingobject"
	bindingreceiver "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/monitor/bindingreceiver"
	dispenseexternalrule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/monitor/dispenseexternalrule"
	externalcluster "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/monitor/externalcluster"
	grafanadnsconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/monitor/grafanadnsconfig"
	grafanaenvconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/monitor/grafanaenvconfig"
	grafanainstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/monitor/grafanainstance"
	grafanaintegration "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/monitor/grafanaintegration"
	grafananotificationchannel "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/monitor/grafananotificationchannel"
	grafanaplugin "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/monitor/grafanaplugin"
	grafanassoaccount "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/monitor/grafanassoaccount"
	grafanassocamconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/monitor/grafanassocamconfig"
	grafanassoconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/monitor/grafanassoconfig"
	grafanaversionupgrade "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/monitor/grafanaversionupgrade"
	grafanawhitelistconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/monitor/grafanawhitelistconfig"
	noticecontenttmpl "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/monitor/noticecontenttmpl"
	policybindingobject "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/monitor/policybindingobject"
	policygroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/monitor/policygroup"
	tmpalertgroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/monitor/tmpalertgroup"
	tmpalertrule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/monitor/tmpalertrule"
	tmpcvmagent "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/monitor/tmpcvmagent"
	tmpexporterintegration "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/monitor/tmpexporterintegration"
	tmpexporterintegrationv2 "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/monitor/tmpexporterintegrationv2"
	tmpgrafanaconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/monitor/tmpgrafanaconfig"
	tmpinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/monitor/tmpinstance"
	tmpmanagegrafanaattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/monitor/tmpmanagegrafanaattachment"
	tmpmultiplewrites "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/monitor/tmpmultiplewrites"
	tmpmultiplewriteslistconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/monitor/tmpmultiplewriteslistconfig"
	tmprecordingrule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/monitor/tmprecordingrule"
	tmpscrapejob "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/monitor/tmpscrapejob"
	tmptkealertpolicy "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/monitor/tmptkealertpolicy"
	tmptkebasicconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/monitor/tmptkebasicconfig"
	tmptkeclusteragent "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/monitor/tmptkeclusteragent"
	tmptkeconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/monitor/tmptkeconfig"
	tmptkeglobalnotification "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/monitor/tmptkeglobalnotification"
	tmptkerecordruleyaml "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/monitor/tmptkerecordruleyaml"
	tmptketemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/monitor/tmptketemplate"
	tmptketemplateattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/monitor/tmptketemplateattachment"
	adaptivedynamicstreamingtemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mps/adaptivedynamicstreamingtemplate"
	aianalysistemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mps/aianalysistemplate"
	airecognitiontemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mps/airecognitiontemplate"
	animatedgraphicstemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mps/animatedgraphicstemplate"
	contentreviewtemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mps/contentreviewtemplate"
	editmediaoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mps/editmediaoperation"
	enablescheduleconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mps/enablescheduleconfig"
	enableworkflowconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mps/enableworkflowconfig"
	event "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mps/event"
	executefunctionoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mps/executefunctionoperation"
	flow "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mps/flow"
	imagespritetemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mps/imagespritetemplate"
	input "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mps/input"
	managetaskoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mps/managetaskoperation"
	output "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mps/output"
	personsample "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mps/personsample"
	processlivestreamoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mps/processlivestreamoperation"
	processmediaoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mps/processmediaoperation"
	samplesnapshottemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mps/samplesnapshottemplate"
	schedulemps "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mps/schedule"
	snapshotbytimeoffsettemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mps/snapshotbytimeoffsettemplate"
	startflowoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mps/startflowoperation"
	transcodetemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mps/transcodetemplate"
	watermarktemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mps/watermarktemplate"
	withdrawswatermarkoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mps/withdrawswatermarkoperation"
	wordsample "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mps/wordsample"
	workflow "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mps/workflow"
	authorizationpolicy "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mqtt/authorizationpolicy"
	cacertificate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mqtt/cacertificate"
	devicecertificate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mqtt/devicecertificate"
	httpauthenticator "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mqtt/httpauthenticator"
	instancemqtt "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mqtt/instance"
	instancepublicendpoint "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mqtt/instancepublicendpoint"
	jwksauthenticator "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mqtt/jwksauthenticator"
	jwtauthenticator "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mqtt/jwtauthenticator"
	messageenrichmentrule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mqtt/messageenrichmentrule"
	topicmqtt "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mqtt/topic"
	usermqtt "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mqtt/user"
	accountmysql "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mysql/account"
	accountprivilege "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mysql/accountprivilege"
	auditlogfilemysql "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mysql/auditlogfile"
	auditservicemysql "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mysql/auditservice"
	backupmysql "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mysql/backup"
	backupdownloadrestriction "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mysql/backupdownloadrestriction"
	backupencryptionstatus "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mysql/backupencryptionstatus"
	backuppolicy "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mysql/backuppolicy"
	cloneinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mysql/cloneinstance"
	clslogattachmentmysql "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mysql/clslogattachment"
	database "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mysql/database"
	dbimportjoboperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mysql/dbimportjoboperation"
	deploygroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mysql/deploygroup"
	drinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mysql/drinstance"
	drinstancetomater "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mysql/drinstancetomater"
	instancemysql "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mysql/instance"
	instanceencryptionoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mysql/instanceencryptionoperation"
	isolateinstancemysql "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mysql/isolateinstance"
	localbinlogconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mysql/localbinlogconfig"
	paramtemplatemysql "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mysql/paramtemplate"
	passwordcomplexity "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mysql/passwordcomplexity"
	privilege "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mysql/privilege"
	proxymysql "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mysql/proxy"
	proxyaddressconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mysql/proxyaddressconfig"
	readonlyinstancemysql "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mysql/readonlyinstance"
	reloadbalanceproxynode "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mysql/reloadbalanceproxynode"
	remotebackupconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mysql/remotebackupconfig"
	renewdbinstanceoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mysql/renewdbinstanceoperation"
	resetrootaccount "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mysql/resetrootaccount"
	restartdbinstancesoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mysql/restartdbinstancesoperation"
	rogroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mysql/rogroup"
	rogrouploadoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mysql/rogrouploadoperation"
	roinstanceip "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mysql/roinstanceip"
	rollback "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mysql/rollback"
	rollbackstop "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mysql/rollbackstop"
	rostartreplication "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mysql/rostartreplication"
	rostopreplication "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mysql/rostopreplication"
	securitygroupsattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mysql/securitygroupsattachment"
	sslmysql "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mysql/ssl"
	switchforupgrade "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mysql/switchforupgrade"
	switchmasterslaveoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mysql/switchmasterslaveoperation"
	switchproxy "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mysql/switchproxy"
	timewindow "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mysql/timewindow"
	verifyrootaccount "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/mysql/verifyrootaccount"
	gatewayflowmonitor "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/nat/gatewayflowmonitor"
	refreshnatdcroute "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/nat/refreshnatdcroute"
	clusteroceanus "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/oceanus/cluster"
	folder "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/oceanus/folder"
	job "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/oceanus/job"
	jobconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/oceanus/jobconfig"
	jobcopy "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/oceanus/jobcopy"
	resourceoceanus "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/oceanus/resource"
	resourceconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/oceanus/resourceconfig"
	runjob "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/oceanus/runjob"
	stopjob "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/oceanus/stopjob"
	triggerjobsavepoint "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/oceanus/triggerjobsavepoint"
	workspace "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/oceanus/workspace"
	identitycenteroperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/open/identitycenteroperation"
	attachpolicy "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/organization/attachpolicy"
	enablepolicytype "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/organization/enablepolicytype"
	externalsamlidentityprovider "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/organization/externalsamlidentityprovider"
	instanceorganization "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/organization/instance"
	ipwhitelistconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/organization/ipwhitelistconfig"
	memberauthpolicyattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/organization/memberauthpolicyattachment"
	orgidentity "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/organization/orgidentity"
	orgmanagepolicy "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/organization/orgmanagepolicy"
	orgmanagepolicyconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/organization/orgmanagepolicyconfig"
	orgmanagepolicytarget "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/organization/orgmanagepolicytarget"
	orgmember "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/organization/orgmember"
	orgmemberauthidentityattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/organization/orgmemberauthidentityattachment"
	orgmemberemail "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/organization/orgmemberemail"
	orgmemberpolicyattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/organization/orgmemberpolicyattachment"
	orgnode "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/organization/orgnode"
	orgshareunit "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/organization/orgshareunit"
	orgshareunitmember "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/organization/orgshareunitmember"
	orgshareunitmemberv2 "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/organization/orgshareunitmemberv2"
	orgshareunitnode "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/organization/orgshareunitnode"
	orgshareunitresource "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/organization/orgshareunitresource"
	policyorganization "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/organization/policy"
	policysubaccountattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/organization/policysubaccountattachment"
	quitorganizationoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/organization/quitorganizationoperation"
	serviceassign "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/organization/serviceassign"
	auditlogfilepostgres "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/postgres/auditlogfile"
	auditservicepostgres "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/postgres/auditservice"
	accountpostgresql "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/postgresql/account"
	accountprivilegesoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/postgresql/accountprivilegesoperation"
	applyparametertemplateoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/postgresql/applyparametertemplateoperation"
	backupdownloadrestrictionconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/postgresql/backupdownloadrestrictionconfig"
	backupplan "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/postgresql/backupplan"
	backupplanconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/postgresql/backupplanconfig"
	basebackup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/postgresql/basebackup"
	clonedbinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/postgresql/clonedbinstance"
	databasepostgresql "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/postgresql/database"
	deletelogbackupoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/postgresql/deletelogbackupoperation"
	disisolatedbinstanceoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/postgresql/disisolatedbinstanceoperation"
	instancepostgresql "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/postgresql/instance"
	instancehaconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/postgresql/instancehaconfig"
	instancenetworkaccess "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/postgresql/instancenetworkaccess"
	instancesslconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/postgresql/instancesslconfig"
	isolatedbinstanceoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/postgresql/isolatedbinstanceoperation"
	modifyaccountremarkoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/postgresql/modifyaccountremarkoperation"
	modifyswitchtimeperiodoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/postgresql/modifyswitchtimeperiodoperation"
	parameterspostgresql "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/postgresql/parameters"
	parametertemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/postgresql/parametertemplate"
	parametertemplateconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/postgresql/parametertemplateconfig"
	readonlyattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/postgresql/readonlyattachment"
	readonlygroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/postgresql/readonlygroup"
	readonlyinstancepostgresql "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/postgresql/readonlyinstance"
	readonlyinstancev2 "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/postgresql/readonlyinstancev2"
	rebalancereadonlygroupoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/postgresql/rebalancereadonlygroupoperation"
	renewdbinstanceoperationpostgresql "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/postgresql/renewdbinstanceoperation"
	restartdbinstanceoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/postgresql/restartdbinstanceoperation"
	restoredbinstanceobjectsoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/postgresql/restoredbinstanceobjectsoperation"
	securitygroupconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/postgresql/securitygroupconfig"
	timewindowpostgresql "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/postgresql/timewindow"
	dnsaccount "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/private/dnsaccount"
	dnsendpoint "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/private/dnsendpoint"
	dnsextendendpoint "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/private/dnsextendendpoint"
	dnsforwardrule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/private/dnsforwardrule"
	dnsinboundendpoint "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/private/dnsinboundendpoint"
	dnszonevpcattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/private/dnszonevpcattachment"
	recordprivatedns "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/privatedns/record"
	zone "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/privatedns/zone"
	providerconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/providerconfig"
	roleconfigurationoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/provision/roleconfigurationoperation"
	alertchannel "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/pts/alertchannel"
	cronjob "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/pts/cronjob"
	cronjobabort "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/pts/cronjobabort"
	cronjobrestart "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/pts/cronjobrestart"
	file "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/pts/file"
	jobpts "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/pts/job"
	jobabort "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/pts/jobabort"
	projectpts "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/pts/project"
	scenario "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/pts/scenario"
	tmpkeygenerate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/pts/tmpkeygenerate"
	accountredis "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/redis/account"
	auditlog "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/redis/auditlog"
	backupconfigredis "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/redis/backupconfig"
	backupdownloadrestrictionredis "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/redis/backupdownloadrestriction"
	backupencrypt "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/redis/backupencrypt"
	backupoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/redis/backupoperation"
	clearinstanceoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/redis/clearinstanceoperation"
	connectionconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/redis/connectionconfig"
	instanceredis "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/redis/instance"
	instancepasswordpolicyconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/redis/instancepasswordpolicyconfig"
	logdelivery "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/redis/logdelivery"
	maintenancewindow "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/redis/maintenancewindow"
	param "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/redis/param"
	paramtemplateredis "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/redis/paramtemplate"
	readonly "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/redis/readonly"
	renewinstanceoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/redis/renewinstanceoperation"
	replicareadonly "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/redis/replicareadonly"
	replicateattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/redis/replicateattachment"
	securitygroupattachmentredis "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/redis/securitygroupattachment"
	sslredis "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/redis/ssl"
	startupinstanceoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/redis/startupinstanceoperation"
	switchmaster "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/redis/switchmaster"
	upgradecacheversionoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/redis/upgradecacheversionoperation"
	upgrademultizoneoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/redis/upgrademultizoneoperation"
	upgradeproxyversionoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/redis/upgradeproxyversionoperation"
	joinshareunitinvitationoperationreject "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/reject/joinshareunitinvitationoperation"
	ipaddress "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/reserve/ipaddress"
	tableassociation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/route/tableassociation"
	tableentryconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/route/tableentryconfig"
	instancestatusconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/rum/instancestatusconfig"
	offlinelogconfigattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/rum/offlinelogconfigattachment"
	projectrum "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/rum/project"
	projectstatusconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/rum/projectstatusconfig"
	releasefile "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/rum/releasefile"
	tawinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/rum/tawinstance"
	whitelist "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/rum/whitelist"
	customdomainscf "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/scf/customdomain"
	function "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/scf/function"
	functionalias "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/scf/functionalias"
	functioneventinvokeconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/scf/functioneventinvokeconfig"
	functionversion "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/scf/functionversion"
	invokefunction "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/scf/invokefunction"
	layer "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/scf/layer"
	provisionedconcurrencyconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/scf/provisionedconcurrencyconfig"
	reservedconcurrencyconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/scf/reservedconcurrencyconfig"
	scfnamespace "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/scf/scfnamespace"
	syncinvokefunction "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/scf/syncinvokefunction"
	terminateasyncevent "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/scf/terminateasyncevent"
	trigger "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/scf/trigger"
	triggerconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/scf/triggerconfig"
	groupruleset "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/security/groupruleset"
	hbaseinstanceserverless "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/serverless/hbaseinstance"
	batchsendemail "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ses/batchsendemail"
	blacklistdelete "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ses/blacklistdelete"
	domainses "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ses/domain"
	emailaddress "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ses/emailaddress"
	receiver "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ses/receiver"
	sendemail "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ses/sendemail"
	template "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ses/template"
	verifydomain "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ses/verifydomain"
	rulesg "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/sg/rule"
	sign "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/sms/sign"
	templatesms "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/sms/template"
	accountsqlserver "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/sqlserver/account"
	accountdbattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/sqlserver/accountdbattachment"
	basicinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/sqlserver/basicinstance"
	businessintelligencefile "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/sqlserver/businessintelligencefile"
	businessintelligenceinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/sqlserver/businessintelligenceinstance"
	completeexpansion "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/sqlserver/completeexpansion"
	configbackupstrategy "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/sqlserver/configbackupstrategy"
	configdatabasecdc "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/sqlserver/configdatabasecdc"
	configdatabasect "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/sqlserver/configdatabasect"
	configdatabasemdf "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/sqlserver/configdatabasemdf"
	configinstanceparam "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/sqlserver/configinstanceparam"
	configinstancerogroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/sqlserver/configinstancerogroup"
	configinstancesecuritygroups "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/sqlserver/configinstancesecuritygroups"
	configterminatedbinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/sqlserver/configterminatedbinstance"
	databasetde "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/sqlserver/databasetde"
	db "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/sqlserver/db"
	dbinstancesslconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/sqlserver/dbinstancesslconfig"
	fullbackupmigration "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/sqlserver/fullbackupmigration"
	generalbackup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/sqlserver/generalbackup"
	generalclone "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/sqlserver/generalclone"
	generalcloudinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/sqlserver/generalcloudinstance"
	generalcloudroinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/sqlserver/generalcloudroinstance"
	generalcommunication "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/sqlserver/generalcommunication"
	increbackupmigration "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/sqlserver/increbackupmigration"
	instancesqlserver "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/sqlserver/instance"
	instancesslsqlserver "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/sqlserver/instancessl"
	instancetde "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/sqlserver/instancetde"
	migration "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/sqlserver/migration"
	publishsubscribe "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/sqlserver/publishsubscribe"
	readonlyinstancesqlserver "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/sqlserver/readonlyinstance"
	renewdbinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/sqlserver/renewdbinstance"
	renewpostpaiddbinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/sqlserver/renewpostpaiddbinstance"
	restartdbinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/sqlserver/restartdbinstance"
	restoreinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/sqlserver/restoreinstance"
	rollbackinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/sqlserver/rollbackinstance"
	startbackupfullmigration "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/sqlserver/startbackupfullmigration"
	startbackupincrementalmigration "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/sqlserver/startbackupincrementalmigration"
	startxevent "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/sqlserver/startxevent"
	wanipconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/sqlserver/wanipconfig"
	certificatessl "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ssl/certificate"
	checkcertificatechainoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ssl/checkcertificatechainoperation"
	checkcertificatedomainverificationoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ssl/checkcertificatedomainverificationoperation"
	completecertificateoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ssl/completecertificateoperation"
	deploycertificateinstanceoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ssl/deploycertificateinstanceoperation"
	deploycertificaterecordretryoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ssl/deploycertificaterecordretryoperation"
	deploycertificaterecordrollbackoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ssl/deploycertificaterecordrollbackoperation"
	downloadcertificateoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ssl/downloadcertificateoperation"
	freecertificate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ssl/freecertificate"
	paycertificate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ssl/paycertificate"
	replacecertificateoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ssl/replacecertificateoperation"
	revokecertificateoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ssl/revokecertificateoperation"
	updatecertificateinstanceoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ssl/updatecertificateinstanceoperation"
	updatecertificaterecordretryoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ssl/updatecertificaterecordretryoperation"
	updatecertificaterecordrollbackoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ssl/updatecertificaterecordrollbackoperation"
	uploadrevokeletteroperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ssl/uploadrevokeletteroperation"
	productsecret "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ssm/productsecret"
	rotateproductsecret "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ssm/rotateproductsecret"
	secret "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ssm/secret"
	secretversion "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ssm/secretversion"
	secretversionv2 "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ssm/secretversionv2"
	sshkeypairsecret "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/ssm/sshkeypairsecret"
	assumeroleoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/sts/assumeroleoperation"
	validatetxtvalueoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/subdomain/validatetxtvalueoperation"
	privatezoneservice "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/subscribe/privatezoneservice"
	attachmenttag "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tag/attachment"
	attachmentv2tag "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tag/attachmentv2"
	command "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tat/command"
	invocationcommandattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tat/invocationcommandattachment"
	invocationinvokeattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tat/invocationinvokeattachment"
	invoker "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tat/invoker"
	invokerconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tat/invokerconfig"
	clustertcaplus "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tcaplus/cluster"
	idl "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tcaplus/idl"
	table "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tcaplus/table"
	tablegroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tcaplus/tablegroup"
	accesslogconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tcm/accesslogconfig"
	clusterattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tcm/clusterattachment"
	mesh "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tcm/mesh"
	prometheusattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tcm/prometheusattachment"
	tracingconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tcm/tracingconfig"
	queue "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tcmq/queue"
	subscribe "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tcmq/subscribe"
	topictcmq "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tcmq/topic"
	createimagesignatureoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tcr/createimagesignatureoperation"
	customizeddomain "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tcr/customizeddomain"
	deleteimageoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tcr/deleteimageoperation"
	immutabletagrule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tcr/immutabletagrule"
	instancetcr "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tcr/instance"
	managereplicationoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tcr/managereplicationoperation"
	replication "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tcr/replication"
	repository "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tcr/repository"
	serviceaccount "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tcr/serviceaccount"
	tagretentionexecutionconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tcr/tagretentionexecutionconfig"
	tagretentionrule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tcr/tagretentionrule"
	tcrnamespace "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tcr/tcrnamespace"
	token "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tcr/token"
	vpcattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tcr/vpcattachment"
	webhooktrigger "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tcr/webhooktrigger"
	clusteraccess "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tcss/clusteraccess"
	imageregistry "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tcss/imageregistry"
	refreshtaskoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tcss/refreshtaskoperation"
	clustertdcpg "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tdcpg/cluster"
	instancetdcpg "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tdcpg/instance"
	instancetdmq "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tdmq/instance"
	namespaceroleattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tdmq/namespaceroleattachment"
	professionalcluster "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tdmq/professionalcluster"
	rabbitmquser "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tdmq/rabbitmquser"
	rabbitmquserpermission "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tdmq/rabbitmquserpermission"
	rabbitmqvipinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tdmq/rabbitmqvipinstance"
	rabbitmqvirtualhost "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tdmq/rabbitmqvirtualhost"
	rocketmqcluster "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tdmq/rocketmqcluster"
	rocketmqenvironmentrole "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tdmq/rocketmqenvironmentrole"
	rocketmqgroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tdmq/rocketmqgroup"
	rocketmqnamespace "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tdmq/rocketmqnamespace"
	rocketmqrole "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tdmq/rocketmqrole"
	rocketmqtopic "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tdmq/rocketmqtopic"
	rocketmqvipinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tdmq/rocketmqvipinstance"
	roletdmq "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tdmq/role"
	sendrocketmqmessage "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tdmq/sendrocketmqmessage"
	subscription "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tdmq/subscription"
	tdmqnamespace "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tdmq/tdmqnamespace"
	topictdmq "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tdmq/topic"
	topicwithfullid "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tdmq/topicwithfullid"
	cloneinstancetdmysql "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tdmysql/cloneinstance"
	dbinstancetdmysql "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tdmysql/dbinstance"
	dbsbackup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tdmysql/dbsbackup"
	dbsbackuppolicyconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tdmysql/dbsbackuppolicyconfig"
	standbydbinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tdmysql/standbydbinstance"
	usertdmysql "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tdmysql/user"
	userprivilegeconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tdmysql/userprivilegeconfig"
	appconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tem/appconfig"
	application "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tem/application"
	applicationservice "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tem/applicationservice"
	environment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tem/environment"
	gatewaytem "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tem/gateway"
	logconfigtem "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tem/logconfig"
	scalerule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tem/scalerule"
	workload "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tem/workload"
	dcx "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tencentcloud/dcx"
	projecttencentcloud "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tencentcloud/project"
	tag "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tencentcloud/tag"
	accelerationdomain "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/accelerationdomain"
	aliasdomain "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/aliasdomain"
	applicationproxy "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/applicationproxy"
	applicationproxyrule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/applicationproxyrule"
	bindsecuritytemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/bindsecuritytemplate"
	certificateconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/certificateconfig"
	checkcnamestatusoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/checkcnamestatusoperation"
	configgroupversion "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/configgroupversion"
	confirmmultipathgatewayoriginacl "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/confirmmultipathgatewayoriginacl"
	confirmoriginaclupdateoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/confirmoriginaclupdateoperation"
	contentidentifier "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/contentidentifier"
	createclsindexoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/createclsindexoperation"
	customizeerrorpage "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/customizeerrorpage"
	ddosprotectionconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/ddosprotectionconfig"
	deployconfiggroupversion "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/deployconfiggroupversion"
	dnsrecord "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/dnsrecord"
	dnsrecordsstatus "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/dnsrecordsstatus"
	domainsharedcnameattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/domainsharedcnameattachment"
	edgekv "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/edgekv"
	edgekvnamespace "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/edgekvnamespace"
	functionteo "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/function"
	functioncomponentbinding "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/functioncomponentbinding"
	functionreplica "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/functionreplica"
	functionrule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/functionrule"
	functionrulepriority "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/functionrulepriority"
	functionruntimeenvironment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/functionruntimeenvironment"
	identifyzoneoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/identifyzoneoperation"
	importzoneconfigoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/importzoneconfigoperation"
	justintimetranscodetemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/justintimetranscodetemplate"
	l4proxy "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/l4proxy"
	l4proxyrule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/l4proxyrule"
	l7accrule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/l7accrule"
	l7accrulepriorityoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/l7accrulepriorityoperation"
	l7accrulev2 "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/l7accrulev2"
	l7accsetting "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/l7accsetting"
	loadbalancerteo "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/loadbalancer"
	logstore "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/logstore"
	multipathgateway "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/multipathgateway"
	multipathgatewayline "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/multipathgatewayline"
	multipathgatewaysecretkey "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/multipathgatewaysecretkey"
	originacl "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/originacl"
	origingroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/origingroup"
	ownershipverify "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/ownershipverify"
	plan "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/plan"
	prefetchoriginlimit "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/prefetchoriginlimit"
	prefetchtaskoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/prefetchtaskoperation"
	purgetask "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/purgetask"
	realtimelogdelivery "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/realtimelogdelivery"
	ruleengine "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/ruleengine"
	securityapiresource "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/securityapiresource"
	securityapiservice "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/securityapiservice"
	securityclientattester "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/securityclientattester"
	securityipgroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/securityipgroup"
	securityjsinjectionrule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/securityjsinjectionrule"
	securitypolicyconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/securitypolicyconfig"
	sharedcname "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/sharedcname"
	websecuritytemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/websecuritytemplate"
	zoneteo "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/zone"
	zonesetting "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/teo/zonesetting"
	workspaces "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/thpc/workspaces"
	exporttione "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tione/export"
	modelservice "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tione/modelservice"
	notebook "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tione/notebook"
	trainingtask "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tione/trainingtask"
	authattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tke/authattachment"
	clustertke "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tke/cluster"
	clusterattachmenttke "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tke/clusterattachment"
	clusterendpoint "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tke/clusterendpoint"
	nodepool "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tke/nodepool"
	scaleworker "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tke/scaleworker"
	apikeytokenhub "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tokenhub/apikey"
	rocketmqconsumergroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/trocket/rocketmqconsumergroup"
	rocketmqinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/trocket/rocketmqinstance"
	rocketmqroletrocket "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/trocket/rocketmqrole"
	rocketmqtopictrocket "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/trocket/rocketmqtopic"
	cloudnativeapigatewayiprestriction "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tse/cloudnativeapigatewayiprestriction"
	cngwcanaryrule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tse/cngwcanaryrule"
	cngwcertificate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tse/cngwcertificate"
	cngwgateway "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tse/cngwgateway"
	cngwgroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tse/cngwgroup"
	cngwnetwork "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tse/cngwnetwork"
	cngwnetworkaccesscontrol "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tse/cngwnetworkaccesscontrol"
	cngwroute "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tse/cngwroute"
	cngwrouteratelimit "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tse/cngwrouteratelimit"
	cngwservice "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tse/cngwservice"
	cngwserviceratelimit "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tse/cngwserviceratelimit"
	cngwstrategy "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tse/cngwstrategy"
	cngwstrategybindgroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tse/cngwstrategybindgroup"
	instancetse "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tse/instance"
	wafdomains "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tse/wafdomains"
	wafprotection "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tse/wafprotection"
	apigroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tsf/apigroup"
	apiratelimitrule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tsf/apiratelimitrule"
	applicationtsf "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tsf/application"
	applicationconfigtsf "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tsf/applicationconfig"
	applicationfileconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tsf/applicationfileconfig"
	applicationfileconfigrelease "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tsf/applicationfileconfigrelease"
	applicationpublicconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tsf/applicationpublicconfig"
	applicationpublicconfigrelease "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tsf/applicationpublicconfigrelease"
	applicationreleaseconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tsf/applicationreleaseconfig"
	bindapigroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tsf/bindapigroup"
	clustertsf "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tsf/cluster"
	configtemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tsf/configtemplate"
	deploycontainergroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tsf/deploycontainergroup"
	deployvmgroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tsf/deployvmgroup"
	enableunitrule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tsf/enableunitrule"
	grouptsf "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tsf/group"
	instancesattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tsf/instancesattachment"
	lane "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tsf/lane"
	lanerule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tsf/lanerule"
	microservice "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tsf/microservice"
	namespace "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tsf/namespace"
	operatecontainergroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tsf/operatecontainergroup"
	operategroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tsf/operategroup"
	pathrewrite "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tsf/pathrewrite"
	releaseapigroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tsf/releaseapigroup"
	repositorytsf "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tsf/repository"
	task "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tsf/task"
	unitnamespace "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tsf/unitnamespace"
	unitrule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/tsf/unitrule"
	applicationandvideo "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vcube/applicationandvideo"
	applicationandwebplayerlicense "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vcube/applicationandwebplayerlicense"
	renewvideooperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vcube/renewvideooperation"
	instancevdb "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vdb/instance"
	adaptivedynamicstreamingtemplatevod "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vod/adaptivedynamicstreamingtemplate"
	aigcapitoken "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vod/aigcapitoken"
	aigcquota "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vod/aigcquota"
	eventconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vod/eventconfig"
	imagespritetemplatevod "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vod/imagespritetemplate"
	proceduretemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vod/proceduretemplate"
	samplesnapshottemplatevod "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vod/samplesnapshottemplate"
	snapshotbytimeoffsettemplatevod "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vod/snapshotbytimeoffsettemplate"
	subapplication "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vod/subapplication"
	superplayerconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vod/superplayerconfig"
	transcodetemplatevod "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vod/transcodetemplate"
	watermarktemplatevod "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vod/watermarktemplate"
	addresstemplatevpc "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/addresstemplate"
	addresstemplategroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/addresstemplategroup"
	classiclinkattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/classiclinkattachment"
	dhcpassociateaddress "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/dhcpassociateaddress"
	dhcpip "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/dhcpip"
	dnat "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/dnat"
	eip "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/eip"
	eipassociation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/eipassociation"
	enableendpointconnect "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/enableendpointconnect"
	endpoint "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/endpoint"
	endpointservice "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/endpointservice"
	endpointservicewhitelist "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/endpointservicewhitelist"
	flowlog "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/flowlog"
	flowlogconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/flowlogconfig"
	havip "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/havip"
	ipv6cidrblock "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/ipv6cidrblock"
	ipv6eniaddress "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/ipv6eniaddress"
	ipv6subnetcidrblock "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/ipv6subnetcidrblock"
	localgateway "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/localgateway"
	natgateway "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/natgateway"
	natgatewaysnat "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/natgatewaysnat"
	netdetect "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/netdetect"
	networkaclquintuple "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/networkaclquintuple"
	notifyroutes "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/notifyroutes"
	peerconnectacceptoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/peerconnectacceptoperation"
	peerconnectmanager "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/peerconnectmanager"
	peerconnectrejectoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/peerconnectrejectoperation"
	privatenatgateway "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/privatenatgateway"
	privatenatgatewaytranslationaclrule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/privatenatgatewaytranslationaclrule"
	privatenatgatewaytranslationnatrule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/privatenatgatewaytranslationnatrule"
	protocoltemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/protocoltemplate"
	protocoltemplategroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/protocoltemplategroup"
	replacerouteswithroutepolicyconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/replacerouteswithroutepolicyconfig"
	resumesnapshotinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/resumesnapshotinstance"
	routeentry "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/routeentry"
	routepolicy "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/routepolicy"
	routepolicyassociation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/routepolicyassociation"
	routepolicyentries "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/routepolicyentries"
	routetablevpc "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/routetable"
	routetableentry "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/routetableentry"
	securitygroupvpc "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/securitygroup"
	securitygroupliterule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/securitygroupliterule"
	securitygrouprulevpc "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/securitygrouprule"
	snapshotpolicyvpc "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/snapshotpolicy"
	snapshotpolicyattachmentvpc "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/snapshotpolicyattachment"
	snapshotpolicyconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/snapshotpolicyconfig"
	subnet "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/subnet"
	trafficpackage "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/trafficpackage"
	vpc "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/vpc"
	vpcacl "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/vpcacl"
	vpcbandwidthpackage "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/vpcbandwidthpackage"
	vpcbandwidthpackageattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/vpcbandwidthpackageattachment"
	vpnconnection "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/vpnconnection"
	vpncustomergateway "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/vpncustomergateway"
	vpngateway "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/vpngateway"
	vpngatewayroute "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/vpngatewayroute"
	vpnsslclient "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/vpnsslclient"
	vpnsslserver "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/vpnsslserver"
	vpvaclattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpc/vpvaclattachment"
	connectionreset "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpn/connectionreset"
	customergatewayconfigurationdownload "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpn/customergatewayconfigurationdownload"
	gatewayccnroutes "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpn/gatewayccnroutes"
	gatewaysslclientcert "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/vpn/gatewaysslclientcert"
	antifake "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/waf/antifake"
	antiinfoleak "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/waf/antiinfoleak"
	apisecsensitivecustomapiexcluderule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/waf/apisecsensitivecustomapiexcluderule"
	apisecsensitivecustomapiextractrule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/waf/apisecsensitivecustomapiextractrule"
	apisecsensitivecustomeventrule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/waf/apisecsensitivecustomeventrule"
	apisecsensitivecustomrule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/waf/apisecsensitivecustomrule"
	apisecsensitiveprivilegerule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/waf/apisecsensitiveprivilegerule"
	apisecsensitivescenerule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/waf/apisecsensitivescenerule"
	apisecsensitivewhiterule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/waf/apisecsensitivewhiterule"
	attackwhiterule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/waf/attackwhiterule"
	autodenyrules "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/waf/autodenyrules"
	blockpage "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/waf/blockpage"
	botidrule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/waf/botidrule"
	botscenestatusconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/waf/botscenestatusconfig"
	botsceneucbrule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/waf/botsceneucbrule"
	botstatusconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/waf/botstatusconfig"
	cc "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/waf/cc"
	ccautostatus "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/waf/ccautostatus"
	ccsession "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/waf/ccsession"
	clbdomain "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/waf/clbdomain"
	clbinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/waf/clbinstance"
	customrule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/waf/customrule"
	customwhiterule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/waf/customwhiterule"
	domainpostactionconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/waf/domainpostactionconfig"
	instanceattacklogpostconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/waf/instanceattacklogpostconfig"
	ipaccesscontrol "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/waf/ipaccesscontrol"
	ipaccesscontrolv2 "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/waf/ipaccesscontrolv2"
	logpostckafkaflow "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/waf/logpostckafkaflow"
	logpostclsflow "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/waf/logpostclsflow"
	modulestatus "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/waf/modulestatus"
	object "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/waf/object"
	owasprulestatusconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/waf/owasprulestatusconfig"
	owaspruletypeconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/waf/owaspruletypeconfig"
	owaspwhiterule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/waf/owaspwhiterule"
	protectionmode "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/waf/protectionmode"
	ratelimit "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/waf/ratelimit"
	responsepage "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/waf/responsepage"
	saasdomain "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/waf/saasdomain"
	saasinstance "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/waf/saasinstance"
	webshell "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/waf/webshell"
	addcalcenginestoprojectoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/wedata/addcalcenginestoprojectoperation"
	authorizedatasource "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/wedata/authorizedatasource"
	codefile "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/wedata/codefile"
	codefolder "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/wedata/codefolder"
	codepermissions "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/wedata/codepermissions"
	databackfillplan "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/wedata/databackfillplan"
	datasourcewedata "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/wedata/datasource"
	datasourceconfig "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/wedata/datasourceconfig"
	dqrule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/wedata/dqrule"
	functionwedata "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/wedata/function"
	integrationofflinetask "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/wedata/integrationofflinetask"
	integrationrealtimetask "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/wedata/integrationrealtimetask"
	integrationtasknode "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/wedata/integrationtasknode"
	killtriggerworkflowrun "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/wedata/killtriggerworkflowrun"
	lineageattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/wedata/lineageattachment"
	opsalarmrule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/wedata/opsalarmrule"
	opsstoptaskasync "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/wedata/opsstoptaskasync"
	opstask "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/wedata/opstask"
	opstaskowner "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/wedata/opstaskowner"
	projectwedata "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/wedata/project"
	projectmember "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/wedata/projectmember"
	qualityrule "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/wedata/qualityrule"
	qualityrulegroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/wedata/qualityrulegroup"
	reruntriggerworkflowrunasync "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/wedata/reruntriggerworkflowrunasync"
	resourcefile "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/wedata/resourcefile"
	resourcefolder "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/wedata/resourcefolder"
	resourcegroup "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/wedata/resourcegroup"
	resourcegrouptoprojectattachment "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/wedata/resourcegrouptoprojectattachment"
	ruletemplate "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/wedata/ruletemplate"
	runsqlscriptoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/wedata/runsqlscriptoperation"
	script "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/wedata/script"
	sqlfolder "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/wedata/sqlfolder"
	sqlscript "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/wedata/sqlscript"
	stopsqlscriptrunoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/wedata/stopsqlscriptrunoperation"
	submittaskoperation "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/wedata/submittaskoperation"
	submittriggertask "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/wedata/submittriggertask"
	taskwedata "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/wedata/task"
	taskkillinstanceasync "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/wedata/taskkillinstanceasync"
	taskreruninstanceasync "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/wedata/taskreruninstanceasync"
	tasksetsuccessinstanceasync "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/wedata/tasksetsuccessinstanceasync"
	triggertask "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/wedata/triggertask"
	triggerworkflow "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/wedata/triggerworkflow"
	workflowwedata "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/wedata/workflow"
	workflowfolder "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/wedata/workflowfolder"
	workflowpermissions "github.com/crossplane-contrib/provider-tencentcloud/internal/controller/wedata/workflowpermissions"
)

// Setup creates all controllers with the supplied logger and adds them to
// the supplied manager.
func Setup(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		joinshareunitinvitationoperation.Setup,
		extratemplate.Setup,
		authorizationoperation.Setup,
		sandboxinstance.Setup,
		sandboxtool.Setup,
		healthchecktemplate.Setup,
		listener.Setup,
		listeneradditionalcertificateattachment.Setup,
		loadbalancer.Setup,
		loadbalancerbandwidthpackageattachment.Setup,
		rule.Setup,
		targetgroup.Setup,
		targetgrouptarget.Setup,
		bgpinstance.Setup,
		ccblackwhiteip.Setup,
		ccprecisionpolicy.Setup,
		ddosblackwhiteip.Setup,
		ddosgeoipblockconfig.Setup,
		ddosspeedlimitconfig.Setup,
		defaultalarmthreshold.Setup,
		ipalarmthresholdconfig.Setup,
		packetfilterconfig.Setup,
		portaclconfig.Setup,
		protection.Setup,
		protectionpolicy.Setup,
		protectionresource.Setup,
		schedulingdomainusername.Setup,
		gatewayapiapp.Setup,
		gatewayapiappattachment.Setup,
		gatewayapidoc.Setup,
		gatewayimportopenapi.Setup,
		gatewayplugin.Setup,
		gatewaypluginattachment.Setup,
		gatewayupdateapiappkey.Setup,
		gatewayupdateservice.Setup,
		gatewayupstream.Setup,
		api.Setup,
		apikey.Setup,
		apikeyattachment.Setup,
		customdomain.Setup,
		ipstrategy.Setup,
		service.Setup,
		servicerelease.Setup,
		strategyattachment.Setup,
		usageplan.Setup,
		usageplanattachment.Setup,
		applicationconfig.Setup,
		associationconfig.Setup,
		instance.Setup,
		prometheusrule.Setup,
		sampleconfig.Setup,
		attachment.Setup,
		completelifecycle.Setup,
		executescalingpolicy.Setup,
		lifecyclehook.Setup,
		loadbalanceras.Setup,
		notification.Setup,
		protectinstances.Setup,
		removeinstances.Setup,
		scaleininstances.Setup,
		scaleoutinstances.Setup,
		scalingconfig.Setup,
		scalinggroup.Setup,
		scalinggroupstatusconfig.Setup,
		scalingpolicy.Setup,
		schedule.Setup,
		startinstancerefresh.Setup,
		startinstances.Setup,
		stopinstances.Setup,
		track.Setup,
		applyaccountbaselines.Setup,
		disasterrecoveryprotectgroup.Setup,
		disasterrecoverysitepair.Setup,
		disasterrecoveryvpcmapping.Setup,
		instancecopypair.Setup,
		securitygroupmapping.Setup,
		accesswhitelistconfig.Setup,
		accesswhitelistrule.Setup,
		acl.Setup,
		assetsyncflagconfig.Setup,
		assetsyncjoboperation.Setup,
		authmodeconfig.Setup,
		binddeviceaccountkubeconfig.Setup,
		binddeviceresource.Setup,
		device.Setup,
		reconnectionsettingconfig.Setup,
		resource.Setup,
		syncdevicestoioaoperation.Setup,
		user.Setup,
		userdirectory.Setup,
		usergroup.Setup,
		usersynctaskoperation.Setup,
		datasource.Setup,
		datasourcecloud.Setup,
		embedintervalapply.Setup,
		embedtokenapply.Setup,
		project.Setup,
		projectuserrole.Setup,
		userrole.Setup,
		allocationtag.Setup,
		budget.Setup,
		instancebilling.Setup,
		accesskey.Setup,
		group.Setup,
		groupmembership.Setup,
		grouppolicyattachment.Setup,
		messagereceiver.Setup,
		mfaflag.Setup,
		oidcsso.Setup,
		policy.Setup,
		policybyid.Setup,
		policyversion.Setup,
		role.Setup,
		rolebyid.Setup,
		rolepermissionboundaryattachment.Setup,
		rolepolicyattachment.Setup,
		rolepolicyattachmentbyid.Setup,
		rolesso.Setup,
		samlprovider.Setup,
		servicelinkedrole.Setup,
		setpolicyversionconfig.Setup,
		tagroleattachment.Setup,
		updatepasswordruleconfig.Setup,
		usercam.Setup,
		userpermissionboundaryattachment.Setup,
		userpolicyattachment.Setup,
		usersamlconfig.Setup,
		userwo.Setup,
		infointernational.Setup,
		ipwhitelistinternational.Setup,
		taskset.Setup,
		copysnapshotcrossregion.Setup,
		diskbackup.Setup,
		diskbackuprollbackoperation.Setup,
		disksecurityconfiguration.Setup,
		snapshot.Setup,
		snapshotpolicy.Setup,
		snapshotpolicyattachment.Setup,
		snapshotsharepermission.Setup,
		storage.Setup,
		storageattachment.Setup,
		storageset.Setup,
		storagesetattachment.Setup,
		attachmentccn.Setup,
		attachmentv2.Setup,
		bandwidthlimit.Setup,
		ccn.Setup,
		instancesacceptattach.Setup,
		instancesrejectattach.Setup,
		instancesresetattach.Setup,
		routes.Setup,
		routetable.Setup,
		routetableassociateinstanceconfig.Setup,
		routetablebroadcastpolicies.Setup,
		routetableinputpolicies.Setup,
		routetableselectionpolicies.Setup,
		startcpuexpand.Setup,
		dedicatedcluster.Setup,
		dedicatedclusterimagecache.Setup,
		site.Setup,
		instancecdh.Setup,
		domain.Setup,
		urlpurge.Setup,
		urlpush.Setup,
		instancecdwdoris.Setup,
		workloadgroup.Setup,
		dbconfig.Setup,
		instancecdwpg.Setup,
		resetaccountpassword.Setup,
		restartinstance.Setup,
		userhba.Setup,
		etcdinstance.Setup,
		etcdsnapshot.Setup,
		etcdsnapshotpolicy.Setup,
		accessgroup.Setup,
		accessrule.Setup,
		autosnapshotpolicy.Setup,
		autosnapshotpolicyattachment.Setup,
		filesystem.Setup,
		signupcfsservice.Setup,
		snapshotcfs.Setup,
		userquota.Setup,
		addresstemplate.Setup,
		blockignore.Setup,
		clusterfwbypassconfig.Setup,
		clusternatfwswitch.Setup,
		clustervpcfwswitch.Setup,
		edgefirewallswitch.Setup,
		edgepolicy.Setup,
		edgepolicyorderconfig.Setup,
		ipsmodeswitch.Setup,
		natfirewallswitch.Setup,
		natinstance.Setup,
		natpolicy.Setup,
		natpolicyorderconfig.Setup,
		syncasset.Setup,
		syncroute.Setup,
		vpcfirewallswitch.Setup,
		vpcinstance.Setup,
		vpcpolicy.Setup,
		vpcpolicyorderconfig.Setup,
		accessgroupchdfs.Setup,
		accessrulechdfs.Setup,
		filesystemchdfs.Setup,
		lifecyclerule.Setup,
		mountpoint.Setup,
		mountpointattachment.Setup,
		bucketattachment.Setup,
		bucketpicstyle.Setup,
		guetzli.Setup,
		hotlink.Setup,
		mediaanimationtemplate.Setup,
		mediaconcattemplate.Setup,
		mediapicprocesstemplate.Setup,
		mediasmartcovertemplate.Setup,
		mediasnapshottemplate.Setup,
		mediaspeechrecognitiontemplate.Setup,
		mediasuperresolutiontemplate.Setup,
		mediatranscodeprotemplate.Setup,
		mediatranscodetemplate.Setup,
		mediattstemplate.Setup,
		mediavideomontagetemplate.Setup,
		mediavideoprocesstemplate.Setup,
		mediavoiceseparatetemplate.Setup,
		mediawatermarktemplate.Setup,
		originalimageprotection.Setup,
		usergroupciam.Setup,
		userstore.Setup,
		aclrule.Setup,
		connectresource.Setup,
		consumergroup.Setup,
		consumergroupmodifyoffset.Setup,
		datahubtask.Setup,
		datahubtopic.Setup,
		renewinstance.Setup,
		route.Setup,
		systemmaintenancetimeconfig.Setup,
		elasticpublicipv6.Setup,
		albserverattachment.Setup,
		attachmentclb.Setup,
		clslogattachment.Setup,
		customizedconfig.Setup,
		customizedconfigattachment.Setup,
		customizedconfigv2.Setup,
		functiontargetsattachment.Setup,
		instanceclb.Setup,
		instancemixiptargetconfig.Setup,
		instanceslaconfig.Setup,
		lb.Setup,
		listenerclb.Setup,
		listenerdefaultdomain.Setup,
		listenerrule.Setup,
		logset.Setup,
		logtopic.Setup,
		redirection.Setup,
		replacecertforlbs.Setup,
		securitygroupattachment.Setup,
		snatip.Setup,
		targetgroupclb.Setup,
		targetgroupattachment.Setup,
		targetgroupattachmentset.Setup,
		targetgroupinstanceattachment.Setup,
		account.Setup,
		accountpermission.Setup,
		backup.Setup,
		backupstrategy.Setup,
		deletebackupdata.Setup,
		instanceclickhouse.Setup,
		keyvalconfig.Setup,
		recoverbackupjob.Setup,
		xmlconfig.Setup,
		alarm.Setup,
		alarmnotice.Setup,
		ckafkaconsumer.Setup,
		cloudproductlogtask.Setup,
		cloudproductlogtaskv2.Setup,
		config.Setup,
		configattachment.Setup,
		configextra.Setup,
		console.Setup,
		cosrecharge.Setup,
		cosshipper.Setup,
		dashboard.Setup,
		datatransform.Setup,
		delivertask.Setup,
		dlcdeliver.Setup,
		export.Setup,
		index.Setup,
		kafkaconsumer.Setup,
		kafkarecharge.Setup,
		logsetcls.Setup,
		machinegroup.Setup,
		metricsubscribe.Setup,
		noticecontent.Setup,
		openserviceoperation.Setup,
		remotewritetask.Setup,
		scheduledsql.Setup,
		splunkdeliver.Setup,
		topic.Setup,
		webcallback.Setup,
		llmmodelservice.Setup,
		aggregatecompliancepack.Setup,
		aggregateconfigrule.Setup,
		aggregator.Setup,
		alarmpolicy.Setup,
		compliancepack.Setup,
		deliverconfig.Setup,
		recorderconfig.Setup,
		remediation.Setup,
		ruleconfig.Setup,
		startconfigruleevaluationoperation.Setup,
		updateaggregateconfigdeliver.Setup,
		updateconfigdeliver.Setup,
		cluster.Setup,
		clusterinstance.Setup,
		accountfactorybaselineconfig.Setup,
		batch.Setup,
		bucket.Setup,
		bucketdomaincertificateattachment.Setup,
		bucketgenerateinventoryimmediatelyoperation.Setup,
		bucketinventory.Setup,
		bucketobject.Setup,
		bucketpolicy.Setup,
		bucketreferer.Setup,
		bucketversion.Setup,
		objectabortmultipartuploadoperation.Setup,
		objectcopyoperation.Setup,
		objectdownloadoperation.Setup,
		objectrestoreoperation.Setup,
		vectorbucket.Setup,
		vectorbucketpolicy.Setup,
		vectorindex.Setup,
		riskcenter.Setup,
		authenticatedomainowneroperation.Setup,
		backupstream.Setup,
		callbackruleattachment.Setup,
		callbacktemplate.Setup,
		domaincss.Setup,
		domainreferer.Setup,
		enableoptimalswitching.Setup,
		livetranscoderuleattachment.Setup,
		livetranscodetemplate.Setup,
		originstreaminfo.Setup,
		padruleattachment.Setup,
		padtemplate.Setup,
		playauthkeyconfig.Setup,
		playdomaincertattachment.Setup,
		pullstreamtask.Setup,
		pullstreamtaskrestart.Setup,
		pushauthkeyconfig.Setup,
		recordruleattachment.Setup,
		recordtemplate.Setup,
		snapshotruleattachment.Setup,
		snapshottemplate.Setup,
		startstreammonitor.Setup,
		streammonitor.Setup,
		timeshiftruleattachment.Setup,
		timeshifttemplate.Setup,
		watermark.Setup,
		watermarkruleattachment.Setup,
		actiontimer.Setup,
		chcconfig.Setup,
		exportimages.Setup,
		hpccluster.Setup,
		image.Setup,
		imagesharepermission.Setup,
		importimage.Setup,
		instancecvm.Setup,
		instanceset.Setup,
		keypair.Setup,
		launchtemplate.Setup,
		launchtemplatedefaultversion.Setup,
		launchtemplateversion.Setup,
		modifyinstancedisktype.Setup,
		placementgroup.Setup,
		programfpgaimage.Setup,
		rebootinstance.Setup,
		renewhost.Setup,
		renewinstancecvm.Setup,
		repairtaskcontroloperation.Setup,
		reservedinstance.Setup,
		resourcepoolpack.Setup,
		securitygroupattachmentcvm.Setup,
		syncimage.Setup,
		autoopenproversionconfig.Setup,
		licensebindattachment.Setup,
		licenseorder.Setup,
		accountcynosdb.Setup,
		accountprivileges.Setup,
		auditlogfile.Setup,
		auditservice.Setup,
		backupconfig.Setup,
		binlogsavedays.Setup,
		clsdelivery.Setup,
		clustercynosdb.Setup,
		clusterdatabases.Setup,
		clusterpasswordcomplexity.Setup,
		clusterresourcepackagesattachment.Setup,
		clusterslavezone.Setup,
		clustertransparentencrypt.Setup,
		clusterv2.Setup,
		exportinstanceerrorlogs.Setup,
		exportinstanceslowqueries.Setup,
		instanceparam.Setup,
		isolateinstance.Setup,
		libradbinstance.Setup,
		paramtemplate.Setup,
		proxy.Setup,
		proxyendpoint.Setup,
		readonlyinstance.Setup,
		readonlyinstanceexclusiveaccess.Setup,
		reloadproxynode.Setup,
		resourcepackage.Setup,
		restartinstancecynosdb.Setup,
		rollbackcluster.Setup,
		securitygroup.Setup,
		ssl.Setup,
		upgradeproxyversion.Setup,
		wan.Setup,
		acldasb.Setup,
		assetsyncjoboperationdasb.Setup,
		binddeviceaccountpassword.Setup,
		binddeviceaccountprivatekey.Setup,
		binddeviceresourcedasb.Setup,
		cmdtemplate.Setup,
		devicedasb.Setup,
		deviceaccount.Setup,
		devicegroup.Setup,
		devicegroupmembers.Setup,
		resetuser.Setup,
		resourcedasb.Setup,
		userdasb.Setup,
		usergroupdasb.Setup,
		usergroupmembers.Setup,
		analysisspace.Setup,
		cchttppolicy.Setup,
		cchttpspolicy.Setup,
		ccpolicyv2.Setup,
		dayueip.Setup,
		ddosipattachmentv2.Setup,
		ddospolicy.Setup,
		ddospolicyattachment.Setup,
		ddospolicycase.Setup,
		ddospolicyv2.Setup,
		l4rule.Setup,
		l4rulev2.Setup,
		l7rule.Setup,
		l7rulev2.Setup,
		dbdiagreporttask.Setup,
		modifydiagdbinstanceoperation.Setup,
		securityauditlogexporttask.Setup,
		sqlfilter.Setup,
		tdsqlauditlog.Setup,
		dbcustomcluster.Setup,
		dbcustomdisasterrecovergroup.Setup,
		dbcustomnode.Setup,
		nodetodbcustomclusterattachment.Setup,
		gateway.Setup,
		gatewayattachment.Setup,
		gatewayccnroute.Setup,
		instancedc.Setup,
		internetaddress.Setup,
		internetaddressconfig.Setup,
		sharedcxconfig.Setup,
		accountprivilegesdcdb.Setup,
		activatehourinstanceoperation.Setup,
		canceldcnjoboperation.Setup,
		dbinstance.Setup,
		dbparameters.Setup,
		dbsyncmodeconfig.Setup,
		dcdbaccount.Setup,
		encryptattributesconfig.Setup,
		flushbinlogoperation.Setup,
		hourdbinstance.Setup,
		instanceconfig.Setup,
		isolatehourinstanceoperation.Setup,
		securitygroupattachmentdcdb.Setup,
		switchdbinstancehaoperation.Setup,
		extraconfig.Setup,
		adduserstoworkgroupattachment.Setup,
		attachdatamaskpolicy.Setup,
		attachuserpolicyattachment.Setup,
		attachuserpolicyoperation.Setup,
		attachworkgrouppolicyattachment.Setup,
		attachworkgrouppolicyoperation.Setup,
		bindworkgroupstouserattachment.Setup,
		dataengine.Setup,
		datamaskstrategy.Setup,
		datasourcehouseattachment.Setup,
		detachuserpolicyoperation.Setup,
		detachworkgrouppolicyoperation.Setup,
		metadatabase.Setup,
		modifydataenginedescriptionoperation.Setup,
		modifyusertypoperation.Setup,
		renewdataengineoperation.Setup,
		restartdataengineoperation.Setup,
		rollbackdataengineimageoperation.Setup,
		standardengineresourcegroup.Setup,
		standardengineresourcegroupconfiginfo.Setup,
		storelocationconfig.Setup,
		suspendresumedataengine.Setup,
		switchdataengineimageoperation.Setup,
		updatedataengineconfigoperation.Setup,
		updaterowfilteroperation.Setup,
		upgradedataengineimageoperation.Setup,
		userdlc.Setup,
		userdataengineconfig.Setup,
		uservpcconnection.Setup,
		workgroup.Setup,
		customline.Setup,
		domainalias.Setup,
		domaininstance.Setup,
		domainlock.Setup,
		downloadsnapshotoperation.Setup,
		linegroup.Setup,
		modifydomainowneroperation.Setup,
		modifyrecordgroupoperation.Setup,
		packagedomain.Setup,
		packageorder.Setup,
		record.Setup,
		recordgroup.Setup,
		snapshotconfig.Setup,
		comparetask.Setup,
		comparetaskstopoperation.Setup,
		migratejob.Setup,
		migratejobconfig.Setup,
		migratejobresumeoperation.Setup,
		migratejobstartoperation.Setup,
		migrateservice.Setup,
		synccheckjoboperation.Setup,
		syncconfig.Setup,
		syncjob.Setup,
		syncjobconfig.Setup,
		syncjobcontinueoperation.Setup,
		syncjobisolateoperation.Setup,
		syncjobpauseoperation.Setup,
		syncjobrecoveroperation.Setup,
		syncjobresizeoperation.Setup,
		syncjobresumeoperation.Setup,
		syncjobstartoperation.Setup,
		syncjobstopoperation.Setup,
		eventbus.Setup,
		eventconnector.Setup,
		eventrule.Setup,
		eventtarget.Setup,
		eventtransform.Setup,
		putevents.Setup,
		addresstransform.Setup,
		normaladdressreturn.Setup,
		publicaddressadjust.Setup,
		clustereks.Setup,
		containerinstance.Setup,
		publicipv6.Setup,
		publicipv6attachment.Setup,
		diagnose.Setup,
		diagnoseinstance.Setup,
		indexelasticsearch.Setup,
		instanceelasticsearch.Setup,
		logstash.Setup,
		logstashpipeline.Setup,
		restartinstanceoperation.Setup,
		restartkibanaoperation.Setup,
		restartlogstashinstanceoperation.Setup,
		restartnodesoperation.Setup,
		securitygroupelasticsearch.Setup,
		startlogstashpipelineoperation.Setup,
		stoplogstashpipelineoperation.Setup,
		updatepluginsoperation.Setup,
		autoscalestrategy.Setup,
		bootscript.Setup,
		clusterv2emr.Setup,
		deployyarnoperation.Setup,
		emrcluster.Setup,
		usermanager.Setup,
		yarn.Setup,
		eni.Setup,
		eniattachment.Setup,
		ipv4address.Setup,
		ipv6address.Setup,
		sgattachment.Setup,
		audittrack.Setup,
		accountgroup.Setup,
		cfwmanagedconfig.Setup,
		cfwshareroleconfig.Setup,
		edgeaclrule.Setup,
		edgeaclruleorderconfig.Setup,
		membergroupconfig.Setup,
		nataclrule.Setup,
		nataclruleorderconfig.Setup,
		rulegroup.Setup,
		securitygrouprule.Setup,
		securitygroupruleorderconfig.Setup,
		strategy.Setup,
		strategyorderconfig.Setup,
		vpcaclrule.Setup,
		vpcaclruleorderconfig.Setup,
		acceleratearea.Setup,
		endpointgroup.Setup,
		forwardingpolicy.Setup,
		forwardingrule.Setup,
		globalaccelerator.Setup,
		globalacceleratoraclpolicy.Setup,
		globalacceleratoraclrule.Setup,
		globalacceleratoraclruleset.Setup,
		listenerga2.Setup,
		certificate.Setup,
		customheader.Setup,
		domainerrorpage.Setup,
		globaldomain.Setup,
		globaldomaindns.Setup,
		httpdomain.Setup,
		httprule.Setup,
		layer4listener.Setup,
		layer7listener.Setup,
		proxygaap.Setup,
		proxygroup.Setup,
		realserver.Setup,
		securitypolicy.Setup,
		securityrule.Setup,
		instancegwlb.Setup,
		instanceassociatetargetgroup.Setup,
		targetgroupgwlb.Setup,
		targetgroupregisterinstances.Setup,
		vipeipattachment.Setup,
		vipinstanceattachment.Setup,
		centerexternalsamlidentityprovider.Setup,
		centergroup.Setup,
		centerroleassignment.Setup,
		centerroleconfiguration.Setup,
		centerroleconfigurationpermissioncustompoliciesattachment.Setup,
		centerroleconfigurationpermissioncustompolicyattachment.Setup,
		centerroleconfigurationpermissionpolicyattachment.Setup,
		centerscimcredential.Setup,
		centerscimcredentialstatusconfig.Setup,
		centerscimsynchronizationstatus.Setup,
		centeruser.Setup,
		centerusergroupattachment.Setup,
		centerusersyncprovisioning.Setup,
		addresspool.Setup,
		instanceigtm.Setup,
		monitor.Setup,
		packageinstance.Setup,
		packagetask.Setup,
		strategyigtm.Setup,
		organizationmemberoperation.Setup,
		companydirectoryconfig.Setup,
		deliveryserver.Setup,
		deliverystrategy.Setup,
		addressbandwidth.Setup,
		aclkafka.Setup,
		instancekafka.Setup,
		topickafka.Setup,
		userkafka.Setup,
		cloudresourceattachment.Setup,
		externalkey.Setup,
		key.Setup,
		overwritewhiteboxdevicefingerprints.Setup,
		whiteboxkey.Setup,
		addon.Setup,
		addonconfig.Setup,
		asscalinggroup.Setup,
		backupstoragelocation.Setup,
		cancelupgradeplanoperation.Setup,
		clusterextraargsconfig.Setup,
		clustermaintenancewindowandexclusion.Setup,
		clustermasterattachment.Setup,
		clusterrelease.Setup,
		clusterrolloutsequencetagconfig.Setup,
		clusterschedulerpolicyconfig.Setup,
		controlplanelog.Setup,
		encryptionprotection.Setup,
		globalmaintenancewindowandexclusion.Setup,
		healthcheckpolicy.Setup,
		imagecache.Setup,
		logconfig.Setup,
		nativenodepool.Setup,
		rolloutsequence.Setup,
		serverlessnodepool.Setup,
		userpermissions.Setup,
		applydiskbackup.Setup,
		applyinstancesnapshot.Setup,
		blueprint.Setup,
		disk.Setup,
		diskattachment.Setup,
		diskbackuplighthouse.Setup,
		firewallrule.Setup,
		firewalltemplate.Setup,
		instancelighthouse.Setup,
		keypairlighthouse.Setup,
		keypairattachment.Setup,
		rebootinstancelighthouse.Setup,
		renewdisk.Setup,
		renewinstancelighthouse.Setup,
		shareblueprintacrossaccountattachment.Setup,
		snapshotlighthouse.Setup,
		startinstance.Setup,
		stopinstance.Setup,
		hbaseinstance.Setup,
		projectmakers.Setup,
		projectenvs.Setup,
		zonecustomdomain.Setup,
		accountprivilegesmariadb.Setup,
		backuptime.Setup,
		canceldcnjob.Setup,
		dedicatedclusterdbinstance.Setup,
		encryptattributes.Setup,
		flushbinlog.Setup,
		hourdbinstancemariadb.Setup,
		instancemariadb.Setup,
		instanceconfigmariadb.Setup,
		logfileretentionperiod.Setup,
		mariadbaccount.Setup,
		operatehourdbinstance.Setup,
		parameters.Setup,
		renewinstancemariadb.Setup,
		restartinstancemariadb.Setup,
		securitygroups.Setup,
		switchha.Setup,
		streamliveinput.Setup,
		auditlogfilemongodb.Setup,
		auditservicemongodb.Setup,
		instancemongodb.Setup,
		instanceaccount.Setup,
		instancebackup.Setup,
		instancebackupdownloadtask.Setup,
		instancebackuprule.Setup,
		instanceparams.Setup,
		instancesrvconnection.Setup,
		instancessl.Setup,
		instancetransparentdataencryption.Setup,
		readonlyinstancemongodb.Setup,
		scaleupdbinstancecpu.Setup,
		shardinginstance.Setup,
		standbyinstance.Setup,
		alarmnoticemonitor.Setup,
		alarmpolicymonitor.Setup,
		alarmpolicysetdefault.Setup,
		bindingobject.Setup,
		bindingreceiver.Setup,
		dispenseexternalrule.Setup,
		externalcluster.Setup,
		grafanadnsconfig.Setup,
		grafanaenvconfig.Setup,
		grafanainstance.Setup,
		grafanaintegration.Setup,
		grafananotificationchannel.Setup,
		grafanaplugin.Setup,
		grafanassoaccount.Setup,
		grafanassocamconfig.Setup,
		grafanassoconfig.Setup,
		grafanaversionupgrade.Setup,
		grafanawhitelistconfig.Setup,
		noticecontenttmpl.Setup,
		policybindingobject.Setup,
		policygroup.Setup,
		tmpalertgroup.Setup,
		tmpalertrule.Setup,
		tmpcvmagent.Setup,
		tmpexporterintegration.Setup,
		tmpexporterintegrationv2.Setup,
		tmpgrafanaconfig.Setup,
		tmpinstance.Setup,
		tmpmanagegrafanaattachment.Setup,
		tmpmultiplewrites.Setup,
		tmpmultiplewriteslistconfig.Setup,
		tmprecordingrule.Setup,
		tmpscrapejob.Setup,
		tmptkealertpolicy.Setup,
		tmptkebasicconfig.Setup,
		tmptkeclusteragent.Setup,
		tmptkeconfig.Setup,
		tmptkeglobalnotification.Setup,
		tmptkerecordruleyaml.Setup,
		tmptketemplate.Setup,
		tmptketemplateattachment.Setup,
		adaptivedynamicstreamingtemplate.Setup,
		aianalysistemplate.Setup,
		airecognitiontemplate.Setup,
		animatedgraphicstemplate.Setup,
		contentreviewtemplate.Setup,
		editmediaoperation.Setup,
		enablescheduleconfig.Setup,
		enableworkflowconfig.Setup,
		event.Setup,
		executefunctionoperation.Setup,
		flow.Setup,
		imagespritetemplate.Setup,
		input.Setup,
		managetaskoperation.Setup,
		output.Setup,
		personsample.Setup,
		processlivestreamoperation.Setup,
		processmediaoperation.Setup,
		samplesnapshottemplate.Setup,
		schedulemps.Setup,
		snapshotbytimeoffsettemplate.Setup,
		startflowoperation.Setup,
		transcodetemplate.Setup,
		watermarktemplate.Setup,
		withdrawswatermarkoperation.Setup,
		wordsample.Setup,
		workflow.Setup,
		authorizationpolicy.Setup,
		cacertificate.Setup,
		devicecertificate.Setup,
		httpauthenticator.Setup,
		instancemqtt.Setup,
		instancepublicendpoint.Setup,
		jwksauthenticator.Setup,
		jwtauthenticator.Setup,
		messageenrichmentrule.Setup,
		topicmqtt.Setup,
		usermqtt.Setup,
		accountmysql.Setup,
		accountprivilege.Setup,
		auditlogfilemysql.Setup,
		auditservicemysql.Setup,
		backupmysql.Setup,
		backupdownloadrestriction.Setup,
		backupencryptionstatus.Setup,
		backuppolicy.Setup,
		cloneinstance.Setup,
		clslogattachmentmysql.Setup,
		database.Setup,
		dbimportjoboperation.Setup,
		deploygroup.Setup,
		drinstance.Setup,
		drinstancetomater.Setup,
		instancemysql.Setup,
		instanceencryptionoperation.Setup,
		isolateinstancemysql.Setup,
		localbinlogconfig.Setup,
		paramtemplatemysql.Setup,
		passwordcomplexity.Setup,
		privilege.Setup,
		proxymysql.Setup,
		proxyaddressconfig.Setup,
		readonlyinstancemysql.Setup,
		reloadbalanceproxynode.Setup,
		remotebackupconfig.Setup,
		renewdbinstanceoperation.Setup,
		resetrootaccount.Setup,
		restartdbinstancesoperation.Setup,
		rogroup.Setup,
		rogrouploadoperation.Setup,
		roinstanceip.Setup,
		rollback.Setup,
		rollbackstop.Setup,
		rostartreplication.Setup,
		rostopreplication.Setup,
		securitygroupsattachment.Setup,
		sslmysql.Setup,
		switchforupgrade.Setup,
		switchmasterslaveoperation.Setup,
		switchproxy.Setup,
		timewindow.Setup,
		verifyrootaccount.Setup,
		gatewayflowmonitor.Setup,
		refreshnatdcroute.Setup,
		clusteroceanus.Setup,
		folder.Setup,
		job.Setup,
		jobconfig.Setup,
		jobcopy.Setup,
		resourceoceanus.Setup,
		resourceconfig.Setup,
		runjob.Setup,
		stopjob.Setup,
		triggerjobsavepoint.Setup,
		workspace.Setup,
		identitycenteroperation.Setup,
		attachpolicy.Setup,
		enablepolicytype.Setup,
		externalsamlidentityprovider.Setup,
		instanceorganization.Setup,
		ipwhitelistconfig.Setup,
		memberauthpolicyattachment.Setup,
		orgidentity.Setup,
		orgmanagepolicy.Setup,
		orgmanagepolicyconfig.Setup,
		orgmanagepolicytarget.Setup,
		orgmember.Setup,
		orgmemberauthidentityattachment.Setup,
		orgmemberemail.Setup,
		orgmemberpolicyattachment.Setup,
		orgnode.Setup,
		orgshareunit.Setup,
		orgshareunitmember.Setup,
		orgshareunitmemberv2.Setup,
		orgshareunitnode.Setup,
		orgshareunitresource.Setup,
		policyorganization.Setup,
		policysubaccountattachment.Setup,
		quitorganizationoperation.Setup,
		serviceassign.Setup,
		auditlogfilepostgres.Setup,
		auditservicepostgres.Setup,
		accountpostgresql.Setup,
		accountprivilegesoperation.Setup,
		applyparametertemplateoperation.Setup,
		backupdownloadrestrictionconfig.Setup,
		backupplan.Setup,
		backupplanconfig.Setup,
		basebackup.Setup,
		clonedbinstance.Setup,
		databasepostgresql.Setup,
		deletelogbackupoperation.Setup,
		disisolatedbinstanceoperation.Setup,
		instancepostgresql.Setup,
		instancehaconfig.Setup,
		instancenetworkaccess.Setup,
		instancesslconfig.Setup,
		isolatedbinstanceoperation.Setup,
		modifyaccountremarkoperation.Setup,
		modifyswitchtimeperiodoperation.Setup,
		parameterspostgresql.Setup,
		parametertemplate.Setup,
		parametertemplateconfig.Setup,
		readonlyattachment.Setup,
		readonlygroup.Setup,
		readonlyinstancepostgresql.Setup,
		readonlyinstancev2.Setup,
		rebalancereadonlygroupoperation.Setup,
		renewdbinstanceoperationpostgresql.Setup,
		restartdbinstanceoperation.Setup,
		restoredbinstanceobjectsoperation.Setup,
		securitygroupconfig.Setup,
		timewindowpostgresql.Setup,
		dnsaccount.Setup,
		dnsendpoint.Setup,
		dnsextendendpoint.Setup,
		dnsforwardrule.Setup,
		dnsinboundendpoint.Setup,
		dnszonevpcattachment.Setup,
		recordprivatedns.Setup,
		zone.Setup,
		providerconfig.Setup,
		roleconfigurationoperation.Setup,
		alertchannel.Setup,
		cronjob.Setup,
		cronjobabort.Setup,
		cronjobrestart.Setup,
		file.Setup,
		jobpts.Setup,
		jobabort.Setup,
		projectpts.Setup,
		scenario.Setup,
		tmpkeygenerate.Setup,
		accountredis.Setup,
		auditlog.Setup,
		backupconfigredis.Setup,
		backupdownloadrestrictionredis.Setup,
		backupencrypt.Setup,
		backupoperation.Setup,
		clearinstanceoperation.Setup,
		connectionconfig.Setup,
		instanceredis.Setup,
		instancepasswordpolicyconfig.Setup,
		logdelivery.Setup,
		maintenancewindow.Setup,
		param.Setup,
		paramtemplateredis.Setup,
		readonly.Setup,
		renewinstanceoperation.Setup,
		replicareadonly.Setup,
		replicateattachment.Setup,
		securitygroupattachmentredis.Setup,
		sslredis.Setup,
		startupinstanceoperation.Setup,
		switchmaster.Setup,
		upgradecacheversionoperation.Setup,
		upgrademultizoneoperation.Setup,
		upgradeproxyversionoperation.Setup,
		joinshareunitinvitationoperationreject.Setup,
		ipaddress.Setup,
		tableassociation.Setup,
		tableentryconfig.Setup,
		instancestatusconfig.Setup,
		offlinelogconfigattachment.Setup,
		projectrum.Setup,
		projectstatusconfig.Setup,
		releasefile.Setup,
		tawinstance.Setup,
		whitelist.Setup,
		customdomainscf.Setup,
		function.Setup,
		functionalias.Setup,
		functioneventinvokeconfig.Setup,
		functionversion.Setup,
		invokefunction.Setup,
		layer.Setup,
		provisionedconcurrencyconfig.Setup,
		reservedconcurrencyconfig.Setup,
		scfnamespace.Setup,
		syncinvokefunction.Setup,
		terminateasyncevent.Setup,
		trigger.Setup,
		triggerconfig.Setup,
		groupruleset.Setup,
		hbaseinstanceserverless.Setup,
		batchsendemail.Setup,
		blacklistdelete.Setup,
		domainses.Setup,
		emailaddress.Setup,
		receiver.Setup,
		sendemail.Setup,
		template.Setup,
		verifydomain.Setup,
		rulesg.Setup,
		sign.Setup,
		templatesms.Setup,
		accountsqlserver.Setup,
		accountdbattachment.Setup,
		basicinstance.Setup,
		businessintelligencefile.Setup,
		businessintelligenceinstance.Setup,
		completeexpansion.Setup,
		configbackupstrategy.Setup,
		configdatabasecdc.Setup,
		configdatabasect.Setup,
		configdatabasemdf.Setup,
		configinstanceparam.Setup,
		configinstancerogroup.Setup,
		configinstancesecuritygroups.Setup,
		configterminatedbinstance.Setup,
		databasetde.Setup,
		db.Setup,
		dbinstancesslconfig.Setup,
		fullbackupmigration.Setup,
		generalbackup.Setup,
		generalclone.Setup,
		generalcloudinstance.Setup,
		generalcloudroinstance.Setup,
		generalcommunication.Setup,
		increbackupmigration.Setup,
		instancesqlserver.Setup,
		instancesslsqlserver.Setup,
		instancetde.Setup,
		migration.Setup,
		publishsubscribe.Setup,
		readonlyinstancesqlserver.Setup,
		renewdbinstance.Setup,
		renewpostpaiddbinstance.Setup,
		restartdbinstance.Setup,
		restoreinstance.Setup,
		rollbackinstance.Setup,
		startbackupfullmigration.Setup,
		startbackupincrementalmigration.Setup,
		startxevent.Setup,
		wanipconfig.Setup,
		certificatessl.Setup,
		checkcertificatechainoperation.Setup,
		checkcertificatedomainverificationoperation.Setup,
		completecertificateoperation.Setup,
		deploycertificateinstanceoperation.Setup,
		deploycertificaterecordretryoperation.Setup,
		deploycertificaterecordrollbackoperation.Setup,
		downloadcertificateoperation.Setup,
		freecertificate.Setup,
		paycertificate.Setup,
		replacecertificateoperation.Setup,
		revokecertificateoperation.Setup,
		updatecertificateinstanceoperation.Setup,
		updatecertificaterecordretryoperation.Setup,
		updatecertificaterecordrollbackoperation.Setup,
		uploadrevokeletteroperation.Setup,
		productsecret.Setup,
		rotateproductsecret.Setup,
		secret.Setup,
		secretversion.Setup,
		secretversionv2.Setup,
		sshkeypairsecret.Setup,
		assumeroleoperation.Setup,
		validatetxtvalueoperation.Setup,
		privatezoneservice.Setup,
		attachmenttag.Setup,
		attachmentv2tag.Setup,
		command.Setup,
		invocationcommandattachment.Setup,
		invocationinvokeattachment.Setup,
		invoker.Setup,
		invokerconfig.Setup,
		clustertcaplus.Setup,
		idl.Setup,
		table.Setup,
		tablegroup.Setup,
		accesslogconfig.Setup,
		clusterattachment.Setup,
		mesh.Setup,
		prometheusattachment.Setup,
		tracingconfig.Setup,
		queue.Setup,
		subscribe.Setup,
		topictcmq.Setup,
		createimagesignatureoperation.Setup,
		customizeddomain.Setup,
		deleteimageoperation.Setup,
		immutabletagrule.Setup,
		instancetcr.Setup,
		managereplicationoperation.Setup,
		replication.Setup,
		repository.Setup,
		serviceaccount.Setup,
		tagretentionexecutionconfig.Setup,
		tagretentionrule.Setup,
		tcrnamespace.Setup,
		token.Setup,
		vpcattachment.Setup,
		webhooktrigger.Setup,
		clusteraccess.Setup,
		imageregistry.Setup,
		refreshtaskoperation.Setup,
		clustertdcpg.Setup,
		instancetdcpg.Setup,
		instancetdmq.Setup,
		namespaceroleattachment.Setup,
		professionalcluster.Setup,
		rabbitmquser.Setup,
		rabbitmquserpermission.Setup,
		rabbitmqvipinstance.Setup,
		rabbitmqvirtualhost.Setup,
		rocketmqcluster.Setup,
		rocketmqenvironmentrole.Setup,
		rocketmqgroup.Setup,
		rocketmqnamespace.Setup,
		rocketmqrole.Setup,
		rocketmqtopic.Setup,
		rocketmqvipinstance.Setup,
		roletdmq.Setup,
		sendrocketmqmessage.Setup,
		subscription.Setup,
		tdmqnamespace.Setup,
		topictdmq.Setup,
		topicwithfullid.Setup,
		cloneinstancetdmysql.Setup,
		dbinstancetdmysql.Setup,
		dbsbackup.Setup,
		dbsbackuppolicyconfig.Setup,
		standbydbinstance.Setup,
		usertdmysql.Setup,
		userprivilegeconfig.Setup,
		appconfig.Setup,
		application.Setup,
		applicationservice.Setup,
		environment.Setup,
		gatewaytem.Setup,
		logconfigtem.Setup,
		scalerule.Setup,
		workload.Setup,
		dcx.Setup,
		projecttencentcloud.Setup,
		tag.Setup,
		accelerationdomain.Setup,
		aliasdomain.Setup,
		applicationproxy.Setup,
		applicationproxyrule.Setup,
		bindsecuritytemplate.Setup,
		certificateconfig.Setup,
		checkcnamestatusoperation.Setup,
		configgroupversion.Setup,
		confirmmultipathgatewayoriginacl.Setup,
		confirmoriginaclupdateoperation.Setup,
		contentidentifier.Setup,
		createclsindexoperation.Setup,
		customizeerrorpage.Setup,
		ddosprotectionconfig.Setup,
		deployconfiggroupversion.Setup,
		dnsrecord.Setup,
		dnsrecordsstatus.Setup,
		domainsharedcnameattachment.Setup,
		edgekv.Setup,
		edgekvnamespace.Setup,
		functionteo.Setup,
		functioncomponentbinding.Setup,
		functionreplica.Setup,
		functionrule.Setup,
		functionrulepriority.Setup,
		functionruntimeenvironment.Setup,
		identifyzoneoperation.Setup,
		importzoneconfigoperation.Setup,
		justintimetranscodetemplate.Setup,
		l4proxy.Setup,
		l4proxyrule.Setup,
		l7accrule.Setup,
		l7accrulepriorityoperation.Setup,
		l7accrulev2.Setup,
		l7accsetting.Setup,
		loadbalancerteo.Setup,
		logstore.Setup,
		multipathgateway.Setup,
		multipathgatewayline.Setup,
		multipathgatewaysecretkey.Setup,
		originacl.Setup,
		origingroup.Setup,
		ownershipverify.Setup,
		plan.Setup,
		prefetchoriginlimit.Setup,
		prefetchtaskoperation.Setup,
		purgetask.Setup,
		realtimelogdelivery.Setup,
		ruleengine.Setup,
		securityapiresource.Setup,
		securityapiservice.Setup,
		securityclientattester.Setup,
		securityipgroup.Setup,
		securityjsinjectionrule.Setup,
		securitypolicyconfig.Setup,
		sharedcname.Setup,
		websecuritytemplate.Setup,
		zoneteo.Setup,
		zonesetting.Setup,
		workspaces.Setup,
		exporttione.Setup,
		modelservice.Setup,
		notebook.Setup,
		trainingtask.Setup,
		authattachment.Setup,
		clustertke.Setup,
		clusterattachmenttke.Setup,
		clusterendpoint.Setup,
		nodepool.Setup,
		scaleworker.Setup,
		apikeytokenhub.Setup,
		rocketmqconsumergroup.Setup,
		rocketmqinstance.Setup,
		rocketmqroletrocket.Setup,
		rocketmqtopictrocket.Setup,
		cloudnativeapigatewayiprestriction.Setup,
		cngwcanaryrule.Setup,
		cngwcertificate.Setup,
		cngwgateway.Setup,
		cngwgroup.Setup,
		cngwnetwork.Setup,
		cngwnetworkaccesscontrol.Setup,
		cngwroute.Setup,
		cngwrouteratelimit.Setup,
		cngwservice.Setup,
		cngwserviceratelimit.Setup,
		cngwstrategy.Setup,
		cngwstrategybindgroup.Setup,
		instancetse.Setup,
		wafdomains.Setup,
		wafprotection.Setup,
		apigroup.Setup,
		apiratelimitrule.Setup,
		applicationtsf.Setup,
		applicationconfigtsf.Setup,
		applicationfileconfig.Setup,
		applicationfileconfigrelease.Setup,
		applicationpublicconfig.Setup,
		applicationpublicconfigrelease.Setup,
		applicationreleaseconfig.Setup,
		bindapigroup.Setup,
		clustertsf.Setup,
		configtemplate.Setup,
		deploycontainergroup.Setup,
		deployvmgroup.Setup,
		enableunitrule.Setup,
		grouptsf.Setup,
		instancesattachment.Setup,
		lane.Setup,
		lanerule.Setup,
		microservice.Setup,
		namespace.Setup,
		operatecontainergroup.Setup,
		operategroup.Setup,
		pathrewrite.Setup,
		releaseapigroup.Setup,
		repositorytsf.Setup,
		task.Setup,
		unitnamespace.Setup,
		unitrule.Setup,
		applicationandvideo.Setup,
		applicationandwebplayerlicense.Setup,
		renewvideooperation.Setup,
		instancevdb.Setup,
		adaptivedynamicstreamingtemplatevod.Setup,
		aigcapitoken.Setup,
		aigcquota.Setup,
		eventconfig.Setup,
		imagespritetemplatevod.Setup,
		proceduretemplate.Setup,
		samplesnapshottemplatevod.Setup,
		snapshotbytimeoffsettemplatevod.Setup,
		subapplication.Setup,
		superplayerconfig.Setup,
		transcodetemplatevod.Setup,
		watermarktemplatevod.Setup,
		addresstemplatevpc.Setup,
		addresstemplategroup.Setup,
		classiclinkattachment.Setup,
		dhcpassociateaddress.Setup,
		dhcpip.Setup,
		dnat.Setup,
		eip.Setup,
		eipassociation.Setup,
		enableendpointconnect.Setup,
		endpoint.Setup,
		endpointservice.Setup,
		endpointservicewhitelist.Setup,
		flowlog.Setup,
		flowlogconfig.Setup,
		havip.Setup,
		ipv6cidrblock.Setup,
		ipv6eniaddress.Setup,
		ipv6subnetcidrblock.Setup,
		localgateway.Setup,
		natgateway.Setup,
		natgatewaysnat.Setup,
		netdetect.Setup,
		networkaclquintuple.Setup,
		notifyroutes.Setup,
		peerconnectacceptoperation.Setup,
		peerconnectmanager.Setup,
		peerconnectrejectoperation.Setup,
		privatenatgateway.Setup,
		privatenatgatewaytranslationaclrule.Setup,
		privatenatgatewaytranslationnatrule.Setup,
		protocoltemplate.Setup,
		protocoltemplategroup.Setup,
		replacerouteswithroutepolicyconfig.Setup,
		resumesnapshotinstance.Setup,
		routeentry.Setup,
		routepolicy.Setup,
		routepolicyassociation.Setup,
		routepolicyentries.Setup,
		routetablevpc.Setup,
		routetableentry.Setup,
		securitygroupvpc.Setup,
		securitygroupliterule.Setup,
		securitygrouprulevpc.Setup,
		snapshotpolicyvpc.Setup,
		snapshotpolicyattachmentvpc.Setup,
		snapshotpolicyconfig.Setup,
		subnet.Setup,
		trafficpackage.Setup,
		vpc.Setup,
		vpcacl.Setup,
		vpcbandwidthpackage.Setup,
		vpcbandwidthpackageattachment.Setup,
		vpnconnection.Setup,
		vpncustomergateway.Setup,
		vpngateway.Setup,
		vpngatewayroute.Setup,
		vpnsslclient.Setup,
		vpnsslserver.Setup,
		vpvaclattachment.Setup,
		connectionreset.Setup,
		customergatewayconfigurationdownload.Setup,
		gatewayccnroutes.Setup,
		gatewaysslclientcert.Setup,
		antifake.Setup,
		antiinfoleak.Setup,
		apisecsensitivecustomapiexcluderule.Setup,
		apisecsensitivecustomapiextractrule.Setup,
		apisecsensitivecustomeventrule.Setup,
		apisecsensitivecustomrule.Setup,
		apisecsensitiveprivilegerule.Setup,
		apisecsensitivescenerule.Setup,
		apisecsensitivewhiterule.Setup,
		attackwhiterule.Setup,
		autodenyrules.Setup,
		blockpage.Setup,
		botidrule.Setup,
		botscenestatusconfig.Setup,
		botsceneucbrule.Setup,
		botstatusconfig.Setup,
		cc.Setup,
		ccautostatus.Setup,
		ccsession.Setup,
		clbdomain.Setup,
		clbinstance.Setup,
		customrule.Setup,
		customwhiterule.Setup,
		domainpostactionconfig.Setup,
		instanceattacklogpostconfig.Setup,
		ipaccesscontrol.Setup,
		ipaccesscontrolv2.Setup,
		logpostckafkaflow.Setup,
		logpostclsflow.Setup,
		modulestatus.Setup,
		object.Setup,
		owasprulestatusconfig.Setup,
		owaspruletypeconfig.Setup,
		owaspwhiterule.Setup,
		protectionmode.Setup,
		ratelimit.Setup,
		responsepage.Setup,
		saasdomain.Setup,
		saasinstance.Setup,
		webshell.Setup,
		addcalcenginestoprojectoperation.Setup,
		authorizedatasource.Setup,
		codefile.Setup,
		codefolder.Setup,
		codepermissions.Setup,
		databackfillplan.Setup,
		datasourcewedata.Setup,
		datasourceconfig.Setup,
		dqrule.Setup,
		functionwedata.Setup,
		integrationofflinetask.Setup,
		integrationrealtimetask.Setup,
		integrationtasknode.Setup,
		killtriggerworkflowrun.Setup,
		lineageattachment.Setup,
		opsalarmrule.Setup,
		opsstoptaskasync.Setup,
		opstask.Setup,
		opstaskowner.Setup,
		projectwedata.Setup,
		projectmember.Setup,
		qualityrule.Setup,
		qualityrulegroup.Setup,
		reruntriggerworkflowrunasync.Setup,
		resourcefile.Setup,
		resourcefolder.Setup,
		resourcegroup.Setup,
		resourcegrouptoprojectattachment.Setup,
		ruletemplate.Setup,
		runsqlscriptoperation.Setup,
		script.Setup,
		sqlfolder.Setup,
		sqlscript.Setup,
		stopsqlscriptrunoperation.Setup,
		submittaskoperation.Setup,
		submittriggertask.Setup,
		taskwedata.Setup,
		taskkillinstanceasync.Setup,
		taskreruninstanceasync.Setup,
		tasksetsuccessinstanceasync.Setup,
		triggertask.Setup,
		triggerworkflow.Setup,
		workflowwedata.Setup,
		workflowfolder.Setup,
		workflowpermissions.Setup,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}
